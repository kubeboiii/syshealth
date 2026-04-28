package collector

import (
	"sort"

	"github.com/shirou/gopsutil/v3/process"
)

func CollectProcesses() ([]ProcessData, []ProcessData, error) {
	procs, err := process.Processes()
	if err != nil {
		return nil, nil, err
	}

	var all []ProcessData
	for _, p := range procs {
		name, _ := p.Name()
		cpuPct, _ := p.CPUPercent()
		memPct, _ := p.MemoryPercent()
		all = append(all, ProcessData{
			PID:        p.Pid,
			Name:       name,
			CPUPercent: cpuPct,
			MemPercent: memPct,
		})
	}

	// Top 5 by CPU
	byCPU := make([]ProcessData, len(all))
	copy(byCPU, all)
	sort.Slice(byCPU, func(i, j int) bool {
		return byCPU[i].CPUPercent > byCPU[j].CPUPercent
	})
	if len(byCPU) > 5 {
		byCPU = byCPU[:5]
	}

	// Top 5 by Memory
	byMem := make([]ProcessData, len(all))
	copy(byMem, all)
	sort.Slice(byMem, func(i, j int) bool {
		return byMem[i].MemPercent > byMem[j].MemPercent
	})
	if len(byMem) > 5 {
		byMem = byMem[:5]
	}

	return byCPU, byMem, nil
}
