package main

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"syshealth/alert"
	"syshealth/collector"
	"syshealth/reporter"
)

func main() {
	var watchInterval int
	var useJSON bool
	var runAlert bool

	rootCmd := &cobra.Command{
		Use:   "syshealth",
		Short: "System health monitor",
		RunE: func(cmd *cobra.Command, args []string) error {
			var rep reporter.Reporter
			if useJSON {
				rep = reporter.JSONReporter{}
			} else {
				rep = reporter.PrettyReporter{}
			}

			configPath := "config.yaml"

			run := func() bool {
				data := collector.GetAll()
				rep.Report(data)
				if runAlert {
					if err := alert.Check(data, configPath); err != nil {
						return false
					}
				}
				return true
			}

			if watchInterval > 0 {
				ok := run()
				if !ok {
					os.Exit(1)
				}
				ticker := time.NewTicker(time.Duration(watchInterval) * time.Second)
				defer ticker.Stop()
				for range ticker.C {
					fmt.Print("\033[H\033[2J")
					ok := run()
					if !ok {
						os.Exit(1)
					}
				}
			} else {
				ok := run()
				if !ok {
					os.Exit(1)
				}
			}
			return nil
		},
	}

	rootCmd.Flags().IntVar(&watchInterval, "watch", 0, "refresh interval in seconds (0 = run once)")
	rootCmd.Flags().BoolVar(&useJSON, "json", false, "output as JSON")
	rootCmd.Flags().BoolVar(&runAlert, "alert", false, "check alert thresholds")

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
