package collector

import (
	"fmt"
	"os"
	"time"
)

type MemoryData struct {
	Total       uint64
	Used        uint64
	Available   uint64
	UsedPercent float64
}

type DiskData struct {
	MountPoint  string
	Total       uint64
	Used        uint64
	Free        uint64
	UsedPercent float64
}

type ProcessData struct {
	PID        int32
	Name       string
	CPUPercent float64
	MemPercent float32
}

type SystemData struct {
	Timestamp    time.Time
	CPU          []float64
	Memory       MemoryData
	Disks        []DiskData
	Processes    []ProcessData
	ProcessesMem []ProcessData
}

func GetAll() SystemData {
	data := SystemData{
		Timestamp: time.Now(),
	}

	cpuData, err := CollectCPU()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: CPU collection failed: %v\n", err)
	} else {
		data.CPU = cpuData
	}

	memData, err := CollectMemory()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Memory collection failed: %v\n", err)
	} else {
		data.Memory = memData
	}

	diskData, err := CollectDisks()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Disk collection failed: %v\n", err)
	} else {
		data.Disks = diskData
	}

	procs, procsMem, err := CollectProcesses()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Process collection failed: %v\n", err)
	} else {
		data.Processes = procs
		data.ProcessesMem = procsMem
	}

	return data
}
