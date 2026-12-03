//go:build linux

package networkintelligence

import (
	"context"
	"errors"
	"net"
	"os"
	"testing"
	"time"
)

func TestCaptureStopsObservationAtPacketBudget(t *testing.T) {
	if os.Getenv("ANTIMAGE_CAPTURE_E2E") != "1" {
		t.Skip("requires isolated Linux with CAP_NET_RAW")
	}
	udp, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer udp.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ready := make(chan struct{})
	result := make(chan error, 1)
	var final CaptureStatistics
	go func() {
		result <- runCapture(ctx, CaptureConfig{Interface: "lo", MaxPacketsPerSecond: 1, Statistics: func(s CaptureStatistics) { final = s }}, func(CapturedPacket) {}, func() { close(ready) })
	}()
	select {
	case <-ready:
	case err := <-result:
		t.Fatalf("capture startup: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	for range 4 {
		if _, err := udp.WriteTo([]byte("budget-fixture"), udp.LocalAddr()); err != nil {
			t.Fatal(err)
		}
	}
	select {
	case err := <-result:
		if !errors.Is(err, ErrCaptureBudget) || !final.BudgetExceeded || final.ReceivedPackets != 2 {
			t.Fatalf("budget error=%v statistics=%+v", err, final)
		}
	case <-ctx.Done():
		t.Fatal("packet budget did not close observation socket")
	}
	// The application socket remains available after observation stops.
	if _, err := udp.WriteTo([]byte("vpn-path-still-open"), udp.LocalAddr()); err != nil {
		t.Fatal(err)
	}
}

func TestCaptureLoopbackRealTCPUDP(t *testing.T) {
	if os.Getenv("ANTIMAGE_CAPTURE_E2E") != "1" {
		t.Skip("requires isolated Linux with CAP_NET_RAW")
	}
	udp, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer udp.Close()
	tcp, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer tcp.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	seen := make(chan string, 64)
	done := make(chan error, 1)
	ready := make(chan struct{})
	startupAt := time.Now()
	var statistics CaptureStatistics
	go func() {
		done <- runCapture(ctx, CaptureConfig{Interface: "lo", Statistics: func(s CaptureStatistics) { statistics = s }}, func(p CapturedPacket) {
			port := int(p.Metadata.Tuple.Destination.Port())
			if port == udp.LocalAddr().(*net.UDPAddr).Port || port == tcp.Addr().(*net.TCPAddr).Port {
				select {
				case seen <- p.Metadata.Tuple.Protocol:
				default:
				}
			}
		}, func() { close(ready) })
	}()
	select {
	case <-ready:
		t.Logf("capture ready after %v; TCP/UDP dial deadlines remain 100ms", time.Since(startupAt))
	case err := <-done:
		t.Fatalf("capture startup: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	// Synchronize with actual kernel setup, never a startup sleep. Repeated
	// traffic still verifies both protocols under the original 100ms deadlines.
	ticker := time.NewTicker(30 * time.Millisecond)
	defer ticker.Stop()
	found := make(map[string]bool)
	for len(found) < 2 {
		select {
		case protocol := <-seen:
			found[protocol] = true
		case err := <-done:
			t.Fatalf("capture ended early: %v", err)
		case <-ctx.Done():
			t.Fatalf("missing TCP/UDP metadata: %v", found)
		case <-ticker.C:
			conn, err := net.DialTimeout("udp4", udp.LocalAddr().String(), 100*time.Millisecond)
			if err != nil {
				t.Fatal(err)
			}
			_, err = conn.Write([]byte("fixture"))
			conn.Close()
			if err != nil {
				t.Fatal(err)
			}
			conn, err = net.DialTimeout("tcp4", tcp.Addr().String(), 100*time.Millisecond)
			if err != nil {
				t.Fatal(err)
			}
			accepted, err := tcp.Accept()
			if err != nil {
				conn.Close()
				t.Fatal(err)
			}
			conn.Close()
			accepted.Close()
		}
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancel: %v", err)
		}
		if statistics.DecodedPackets < 2 || statistics.ReceivedPackets != statistics.DecodedPackets+statistics.RejectedPackets || !statistics.KernelStatisticsAvailable || statistics.KernelPackets < statistics.ReceivedPackets || statistics.ReceiveBufferBytes <= 0 {
			t.Fatalf("invalid capture statistics: %+v", statistics)
		}
	case <-time.After(time.Second):
		t.Fatal("capture did not stop after cancellation")
	}
}
