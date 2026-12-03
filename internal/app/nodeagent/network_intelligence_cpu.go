package nodeagent

import (
	"sort"
	"strconv"
	"strings"
)

const networkCPULimit = 128

// Linux guest/guest_nice are already included in user/nice, so exclude them.
var networkCPUTickFields = [...]string{"user", "nice", "system", "idle", "iowait", "irq", "softirq", "steal"}

type networkCPUInfrastructure struct {
	Core             int     `json:"core"`
	ExecutionPercent float64 `json:"execution_percent"`
	StealPercent     float64 `json:"steal_percent"`
	SoftIRQPercent   float64 `json:"softirq_percent"`
	IOWaitPercent    float64 `json:"iowait_percent"`
}

func isNetworkCPUTick(name string) bool { return strings.HasPrefix(name, "cpu_ticks.") }

func networkCPUIntervals(current, previous map[string]uint64) []networkCPUInfrastructure {
	var result []networkCPUInfrastructure
	for key := range current {
		core, ok := strings.CutPrefix(key, "cpu_ticks.cpu")
		if !ok {
			continue
		}
		core, ok = strings.CutSuffix(core, ".user")
		if !ok {
			continue
		}
		id, err := strconv.ParseUint(core, 10, 16)
		if err != nil {
			continue
		}
		prefix := "cpu_ticks.cpu" + core + "."
		var delta [8]uint64
		var total uint64
		valid := true
		for i, field := range networkCPUTickFields {
			now, present := current[prefix+field]
			before, existed := previous[prefix+field]
			if !present || !existed || now < before {
				valid = false
				break
			}
			delta[i] = now - before
			if ^uint64(0)-total < delta[i] {
				valid = false
				break
			}
			total += delta[i]
		}
		if !valid || total == 0 {
			continue
		}
		percent := func(ticks uint64) float64 { return 100 * float64(ticks) / float64(total) }
		// Executed time excludes idle, I/O wait and stolen time. SoftIRQ is a
		// subset of execution, not an extra percentage to add to it.
		result = append(result, networkCPUInfrastructure{Core: int(id), ExecutionPercent: percent(total - delta[3] - delta[4] - delta[7]), StealPercent: percent(delta[7]), SoftIRQPercent: percent(delta[6]), IOWaitPercent: percent(delta[4])})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Core < result[j].Core })
	if len(result) > networkCPULimit {
		result = result[:networkCPULimit]
	}
	return result
}
