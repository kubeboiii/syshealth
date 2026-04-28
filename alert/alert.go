package alert

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
	"syshealth/collector"
)

type AlertConfig struct {
	CPU    float64 `yaml:"cpu"`
	Memory float64 `yaml:"memory"`
	Disk   float64 `yaml:"disk"`
}

func Check(data collector.SystemData, configPath string) error {
	f, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("reading config: %w", err)
	}

	var cfg AlertConfig
	if err := yaml.Unmarshal(f, &cfg); err != nil {
		return fmt.Errorf("parsing config: %w", err)
	}

	breached := false

	// Average CPU
	if len(data.CPU) > 0 {
		var sum float64
		for _, c := range data.CPU {
			sum += c
		}
		avg := sum / float64(len(data.CPU))
		if avg > cfg.CPU {
			fmt.Fprintf(os.Stderr, "ALERT: CPU usage %.1f%% exceeds threshold %.1f%%\n", avg, cfg.CPU)
			breached = true
		}
	}

	// Memory
	if data.Memory.UsedPercent > cfg.Memory {
		fmt.Fprintf(os.Stderr, "ALERT: Memory usage %.1f%% exceeds threshold %.1f%%\n", data.Memory.UsedPercent, cfg.Memory)
		breached = true
	}

	// Disks
	for _, d := range data.Disks {
		if d.UsedPercent > cfg.Disk {
			fmt.Fprintf(os.Stderr, "ALERT: Disk %s usage %.1f%% exceeds threshold %.1f%%\n", d.MountPoint, d.UsedPercent, cfg.Disk)
			breached = true
		}
	}

	if breached {
		return fmt.Errorf("one or more alert thresholds exceeded")
	}
	return nil
}
