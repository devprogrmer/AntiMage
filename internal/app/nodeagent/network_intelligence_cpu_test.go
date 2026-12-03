package nodeagent

import (
	"strings"
	"testing"
	"time"
)

func cpuTestCounters(values [8]uint64) map[string]uint64 {
	result := map[string]uint64{}
	for i, field := range networkCPUTickFields {
		result["cpu_ticks.cpu0."+field] = values[i]
	}
	return result
}

func TestNetworkInfrastructureCPUUsesIntervalDeltas(t *testing.T) {
	var sampler networkInfrastructureSampler
	now := time.Now()
	before := cpuTestCounters([8]uint64{100, 0, 100, 600, 100, 50, 25, 25})
	after := cpuTestCounters([8]uint64{120, 0, 110, 650, 105, 53, 27, 35})
	if first := sampler.observe(now, before, nil); len(first.CPUs) != 0 {
		t.Fatal("first sample fabricated percentages")
	}
	got := sampler.observe(now.Add(2*time.Second), after, nil)
	if len(got.CPUs) != 1 {
		t.Fatal(got)
	}
	cpu := got.CPUs[0]
	if cpu.Core != 0 || cpu.ExecutionPercent != 35 || cpu.StealPercent != 10 || cpu.SoftIRQPercent != 2 || cpu.IOWaitPercent != 5 {
		t.Fatal(cpu)
	}
	for name := range got.Rates {
		if strings.HasPrefix(name, "cpu_ticks.") {
			t.Fatal("CPU ticks exposed as network rates")
		}
	}
}

func TestNetworkInfrastructureCPUResetMissingAndStaleUnavailable(t *testing.T) {
	now := time.Now()
	for _, mode := range []string{"reset", "missing", "unchanged", "backward", "old", "overflow"} {
		var sampler networkInfrastructureSampler
		before := cpuTestCounters([8]uint64{100, 0, 100, 600, 100, 50, 25, 25})
		after := cpuTestCounters([8]uint64{120, 0, 110, 650, 105, 53, 27, 35})
		at := now.Add(2 * time.Second)
		sampler.observe(now, before, nil)
		switch mode {
		case "reset":
			after["cpu_ticks.cpu0.user"] = 1
		case "missing":
			delete(after, "cpu_ticks.cpu0.steal")
		case "unchanged":
			after = before
		case "backward":
			at = now.Add(-time.Second)
		case "old":
			at = now.Add(61 * time.Second)
		case "overflow":
			after["cpu_ticks.cpu0.user"] = ^uint64(0)
			after["cpu_ticks.cpu0.nice"] = ^uint64(0)
		}
		if got := sampler.observe(at, after, nil); len(got.CPUs) != 0 {
			t.Fatalf("%s fabricated CPU: %+v", mode, got.CPUs)
		}
	}
}
