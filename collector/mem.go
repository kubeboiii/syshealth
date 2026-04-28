package collector

import (
	"github.com/shirou/gopsutil/v3/mem"
)

func CollectMemory() (MemoryData, error) {
	vmStat, err := mem.VirtualMemory()
	if err != nil {
		return MemoryData{}, err
	}
	return MemoryData{
		Total:       vmStat.Total,
		Used:        vmStat.Used,
		Available:   vmStat.Available,
		UsedPercent: vmStat.UsedPercent,
	}, nil
}
