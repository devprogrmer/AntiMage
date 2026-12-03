//go:build linux

package nodeagent

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	ni "github.com/antimage/antimage/internal/app/networkintelligence"
	"golang.org/x/sys/unix"
)

func TestNetworkInfrastructureCPUActualPressureDiagnostic(t *testing.T) {
	if _, err := os.Stat("/run/antimage-disposable-network-lab"); err != nil {
		t.Skip("CPU pressure is permitted only in the marked disposable guest")
	}
	var allowed unix.CPUSet
	if err := unix.SchedGetaffinity(0, &allowed); err != nil {
		t.Fatal(err)
	}
	core := -1
	for i := 0; i < 128; i++ {
		if allowed.IsSet(i) {
			core = i
			break
		}
	}
	if core < 0 {
		t.Fatal("no bounded CPU available for isolated pressure fixture")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	defer cancel()
	// This child has no descendants, network activity or file writes. Its
	// only CPU loop is killed and joined before the disposable fixture exits.
	child := exec.CommandContext(ctx, "taskset", "-c", strconv.Itoa(core), "sh", "-c", "printf 'ready\\n'; while :; do :; done")
	output, err := child.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = child.Process.Kill(); _ = child.Wait() }()
	line, err := bufio.NewReader(output).ReadString('\n')
	if err != nil || line != "ready\n" {
		t.Fatal("CPU child did not become ready", line, err)
	}
	server := New(Config{DataDir: t.TempDir(), NetworkIntelligenceEnabled: true})
	defer server.stopNetworkIntelligence()
	if _, err = server.networkIntelligenceInfrastructure.Sample(time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	time.Sleep(1100 * time.Millisecond)
	// Consume the production node publication, not a separately constructed
	// diagnostic input. This also verifies the unchanged CPU wire contract.
	var publication struct {
		Infrastructure networkInfrastructure `json:"infrastructure"`
	}
	if err := json.Unmarshal([]byte(server.networkIntelligenceSnapshot()), &publication); err != nil {
		t.Fatal(err)
	}
	sample := publication.Infrastructure
	findings := ni.DiagnoseCPU(sample.SampledAt, sample.SampledAt, sample.IntervalSeconds, sample.CPUs)
	for _, f := range findings {
		if f.Code == "node_high_cpu_execution" && strings.Contains(f.Evidence, fmt.Sprintf("Core %d ", core)) && f.Confidence == "observed" && strings.Contains(f.Recommendation, "not proof") {
			t.Logf("actual pinned-core pressure: %s; %s", f.Evidence, f.Recommendation)
			return
		}
	}
	t.Fatalf("no measured high-CPU evidence from pinned child: cores=%+v findings=%+v", sample.CPUs, findings)
}

func TestNetworkInfrastructureCPUParserBoundsAndGuestAccounting(t *testing.T) {
	raw := "cpu 100 0 0 0 0 0 0 0 90 0\ncpu0 100 2 3 4 5 6 7 8 90 1\nctxt 25\n"
	got, err := parseNetworkCPUTicks(strings.NewReader(raw))
	if err != nil || len(got) != 8 || got["cpu_ticks.cpu0.user"] != 100 || got["cpu_ticks.cpu0.steal"] != 8 {
		t.Fatal(got, err)
	}
	for _, raw := range []string{"cpu0 1 2\n", "cpuX 1 2 3 4 5 6 7 8\n", "cpu0 1 2 3 4 5 6 7 -1\n", "cpu0 1 2 3 4 5 6 7 8\ncpu0 1 2 3 4 5 6 7 8\n"} {
		if _, err := parseNetworkCPUTicks(strings.NewReader(raw)); err == nil {
			t.Fatalf("malformed CPU row accepted: %q", raw)
		}
	}
	var many strings.Builder
	for i := 0; i < networkCPULimit+2; i++ {
		fmt.Fprintf(&many, "cpu%d 1 2 3 4 5 6 7 8\n", i)
	}
	got, err = parseNetworkCPUTicks(strings.NewReader(many.String()))
	if err != nil || got["cpu_ticks.truncated"] != 1 || len(got) != 8*networkCPULimit+1 {
		t.Fatal("CPU cap", len(got), err)
	}
}

func TestNetworkInfrastructureCPUReadsActualProcIntervals(t *testing.T) {
	if _, err := os.Stat("/run/antimage-disposable-network-lab"); err != nil {
		t.Skip("real interval validation belongs to the disposable Linux guest")
	}
	var sampler networkInfrastructureSampler
	first, err := sampler.Sample(time.Now().UTC())
	if err != nil || len(first.CPUs) != 0 {
		t.Fatal("first kernel sample", err)
	}
	time.Sleep(1100 * time.Millisecond)
	second, err := sampler.Sample(time.Now().UTC())
	if err != nil || len(second.CPUs) == 0 || len(second.CPUs) > networkCPULimit {
		t.Fatal("missing real CPU intervals", err)
	}
	for _, cpu := range second.CPUs {
		for _, value := range []float64{cpu.ExecutionPercent, cpu.StealPercent, cpu.SoftIRQPercent, cpu.IOWaitPercent} {
			if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 100 {
				t.Fatalf("invalid real CPU: %+v", cpu)
			}
		}
		if cpu.SoftIRQPercent > cpu.ExecutionPercent {
			t.Fatal("SoftIRQ double counted", cpu)
		}
	}
	back, err := sampler.Sample(second.SampledAt.Add(-2 * time.Second))
	if err != nil || len(back.CPUs) != 0 || !back.SampledAt.Before(second.SampledAt) {
		t.Fatal("backward time returned cached future CPU evidence", err)
	}
	t.Logf("actual procfs CPU intervals: cores=%d window=%s", len(second.CPUs), time.Duration(second.IntervalSeconds*float64(time.Second)))
}
