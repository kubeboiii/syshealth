package reporter

import (
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"syshealth/collector"
)

type PrettyReporter struct{}

func (r PrettyReporter) Report(data collector.SystemData) {
	// Header box
	fmt.Fprintln(os.Stdout, "╔══════════════════════════════════════╗")
	fmt.Fprintln(os.Stdout, "║   SYSTEM HEALTH REPORT               ║")
	fmt.Fprintf(os.Stdout, "║   %-35s║\n", data.Timestamp.Format("Mon Jan  2 15:04:05 2006"))
	fmt.Fprintln(os.Stdout, "╚══════════════════════════════════════╝")
	fmt.Fprintln(os.Stdout)

	// CPU USAGE
	fmt.Fprintln(os.Stdout, "[ CPU USAGE ]")
	for i, pct := range data.CPU {
		bar := makeBar(pct, 20)
		colorFn := pickColor(pct)
		fmt.Fprintf(os.Stdout, "Core %-2d [%s]  %s\n", i, colorFn(bar), colorFn(fmt.Sprintf("%.1f%%", pct)))
	}
	fmt.Fprintln(os.Stdout)

	// MEMORY
	fmt.Fprintln(os.Stdout, "[ MEMORY ]")
	m := data.Memory
	fmt.Fprintf(os.Stdout, "  Used:      %s\n", formatBytes(m.Used))
	fmt.Fprintf(os.Stdout, "  Available: %s\n", formatBytes(m.Available))
	fmt.Fprintf(os.Stdout, "  Total:     %s\n", formatBytes(m.Total))
	bar := makeBar(m.UsedPercent, 20)
	colorFn := pickColor(m.UsedPercent)
	fmt.Fprintf(os.Stdout, "  [%s]  %s\n", colorFn(bar), colorFn(fmt.Sprintf("%.1f%%", m.UsedPercent)))
	fmt.Fprintln(os.Stdout)

	// DISK
	fmt.Fprintln(os.Stdout, "[ DISK ]")
	for _, d := range data.Disks {
		colorFn := pickColor(d.UsedPercent)
		fmt.Fprintf(os.Stdout, "  %-20s %s / %s (%s)\n",
			d.MountPoint,
			formatBytes(d.Used),
			formatBytes(d.Total),
			colorFn(fmt.Sprintf("%.1f%%", d.UsedPercent)),
		)
	}
	fmt.Fprintln(os.Stdout)

	// TOP 5 PROCESSES
	fmt.Fprintln(os.Stdout, "[ TOP 5 PROCESSES ]")
	fmt.Fprintln(os.Stdout)
	fmt.Fprintln(os.Stdout, "  By CPU:")
	printProcessTable(data.Processes)
	fmt.Fprintln(os.Stdout)
	fmt.Fprintln(os.Stdout, "  By Memory:")
	printProcessTable(data.ProcessesMem)
	fmt.Fprintln(os.Stdout)
}

func makeBar(pct float64, width int) string {
	filled := int(pct / 100.0 * float64(width))
	if filled > width {
		filled = width
	}
	empty := width - filled
	return strings.Repeat("█", filled) + strings.Repeat("░", empty)
}

func pickColor(pct float64) func(a ...interface{}) string {
	if pct >= 80 {
		return color.New(color.FgRed).SprintFunc()
	} else if pct >= 60 {
		return color.New(color.FgYellow).SprintFunc()
	}
	return color.New(color.FgGreen).SprintFunc()
}

func formatBytes(b uint64) string {
	const gb = 1024 * 1024 * 1024
	const mb = 1024 * 1024
	if b >= gb {
		return fmt.Sprintf("%.1f GB", float64(b)/float64(gb))
	}
	return fmt.Sprintf("%.1f MB", float64(b)/float64(mb))
}

func printProcessTable(procs []collector.ProcessData) {
	fmt.Fprintf(os.Stdout, "  %-8s %-25s %-10s %-10s\n", "PID", "NAME", "CPU%", "MEM%")
	fmt.Fprintf(os.Stdout, "  %s\n", strings.Repeat("-", 55))
	for _, p := range procs {
		fmt.Fprintf(os.Stdout, "  %-8d %-25s %-10.2f %-10.2f\n",
			p.PID, p.Name, p.CPUPercent, p.MemPercent)
	}
}
