package networkintelligence

import (
	"math"
	"strings"
	"testing"
	"time"
)

func TestCPUDiagnosticsRequireConsistentRecentIntervals(t *testing.T) {
	now := time.Now().UTC()
	core := CPUInterval{Core: 2, ExecutionPercent: 90, StealPercent: 10, SoftIRQPercent: 30}
	got := DiagnoseCPU(now, now, 5, []CPUInterval{core})
	if len(got) != 3 {
		t.Fatalf("missing measured CPU findings: %+v", got)
	}
	for _, f := range got {
		if f.Confidence != "observed" || !strings.Contains(f.Evidence, "Core 2") || !strings.Contains(f.Recommendation, "not proof") {
			t.Fatal(f)
		}
	}
	for _, at := range []time.Time{{}, now.Add(time.Nanosecond), now.Add(-time.Minute)} {
		if len(DiagnoseCPU(at, now, 5, []CPUInterval{core})) != 0 {
			t.Fatal("invalid timestamp accepted", at)
		}
	}
	for _, interval := range []float64{0, -1, 61, math.NaN(), math.Inf(1)} {
		if len(DiagnoseCPU(now, now, interval, []CPUInterval{core})) != 0 {
			t.Fatal("invalid interval accepted", interval)
		}
	}
	for _, bad := range []CPUInterval{
		{Core: -1, ExecutionPercent: 99}, {Core: 1, ExecutionPercent: math.NaN()}, {Core: 1, ExecutionPercent: math.Inf(1)},
		{Core: 1, ExecutionPercent: 101}, {Core: 1, ExecutionPercent: 90, StealPercent: 20},
		{Core: 1, ExecutionPercent: 90, SoftIRQPercent: 91}, {Core: 1, ExecutionPercent: 90, IOWaitPercent: -1},
	} {
		if got := DiagnoseCPU(now, now, 5, []CPUInterval{bad}); len(got) != 0 {
			t.Fatalf("invalid core accepted: %+v %+v", bad, got)
		}
	}
	if got := DiagnoseCPU(now, now, 5, []CPUInterval{{Core: 0, ExecutionPercent: 89.9, StealPercent: 9.9}}); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestCPUDiagnosticsBoundedDeterministicAndNoCauseClaim(t *testing.T) {
	now := time.Now().UTC()
	cores := make([]CPUInterval, 129)
	for i := range cores {
		cores[i] = CPUInterval{Core: i, ExecutionPercent: 1}
	}
	cores[128].ExecutionPercent = 100
	if got := DiagnoseCPU(now, now, 5, cores); len(got) != 0 {
		t.Fatal("read beyond128-core bound", got)
	}
	got := DiagnoseCPU(now, now, 5, []CPUInterval{{Core: 7, ExecutionPercent: 95}, {Core: 2, ExecutionPercent: 95}, {Core: 2, ExecutionPercent: 100}})
	if len(got) != 1 || got[0].Code != "node_high_cpu_execution" || !strings.Contains(got[0].Evidence, "Core 2") || !strings.Contains(got[0].Evidence, "95%") {
		t.Fatal(got)
	}
	got = DiagnoseCPU(now, now, 5, []CPUInterval{{Core: 1, IOWaitPercent: 20}})
	if len(got) != 1 || got[0].Code != "node_high_io_wait" || !strings.Contains(got[0].Evidence, "approximate") {
		t.Fatal(got)
	}
}
