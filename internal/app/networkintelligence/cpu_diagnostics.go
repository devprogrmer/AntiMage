package networkintelligence

import (
	"fmt"
	"math"
	"time"
)

// CPUInterval is the existing per-core procfs interval wire format. SoftIRQ is
// part of execution; I/O wait is approximate kernel accounting, not blocked CPU.
type CPUInterval struct {
	Core             int     `json:"core"`
	ExecutionPercent float64 `json:"execution_percent"`
	StealPercent     float64 `json:"steal_percent"`
	SoftIRQPercent   float64 `json:"softirq_percent"`
	IOWaitPercent    float64 `json:"iowait_percent"`
}

// DiagnoseCPU emits bounded observed pressure advisories, never a proven cause
// of user lag. Thresholds are display policy, not hardware capacity guarantees.
func DiagnoseCPU(at, now time.Time, interval float64, cores []CPUInterval) []Finding {
	if at.IsZero() || at.After(now) || now.Sub(at) >= time.Minute || !finiteCPU(interval) || interval <= 0 || interval > 60 {
		return nil
	}
	var winners [4]CPUInterval
	var values [4]float64
	seen := make(map[int]bool, min(len(cores), 128))
	for _, core := range cores[:min(len(cores), 128)] {
		if core.Core < 0 || core.Core > 65535 || seen[core.Core] {
			continue
		}
		seen[core.Core] = true
		observations := [4]float64{core.ExecutionPercent, core.StealPercent, core.SoftIRQPercent, core.IOWaitPercent}
		valid := true
		for _, v := range observations {
			if !finiteCPU(v) || v < 0 || v > 100 {
				valid = false
				break
			}
		}
		if !valid || core.SoftIRQPercent > core.ExecutionPercent+1e-6 || core.ExecutionPercent+core.StealPercent+core.IOWaitPercent > 100+1e-6 {
			continue
		}
		for i, v := range observations {
			if v > values[i] || (v == values[i] && core.Core < winners[i].Core) {
				winners[i], values[i] = core, v
			}
		}
	}
	var findings []Finding
	for i, metric := range []struct {
		code, label string
		threshold   float64
	}{
		{"node_high_cpu_execution", "CPU execution", 90},
		{"node_high_cpu_steal", "CPU steal", 10},
		{"node_high_softirq", "SoftIRQ (subset of execution)", 30},
		{"node_high_io_wait", "approximate kernel I/O wait", 20},
	} {
		if values[i] >= metric.threshold {
			findings = append(findings, Finding{Code: metric.code, Severity: "warning", Confidence: "observed", Evidence: fmt.Sprintf("Core %d averaged %.3g%% %s over %.3g s (advisory threshold %.3g%%)", winners[i].Core, values[i], metric.label, interval, metric.threshold), Recommendation: "Compare resource and path observations over the same interval; this is not proof of the cause of lag"})
		}
	}
	return findings
}

func finiteCPU(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }
