package collector

import (
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
)

func CollectCPU() ([]float64, error) {
	percentages, err := cpu.Percent(time.Second, true)
	if err != nil {
		return nil, err
	}
	return percentages, nil
}
