package reporter

import (
	"encoding/json"
	"fmt"
	"os"

	"syshealth/collector"
)

// Reporter is the shared interface for all reporters.
type Reporter interface {
	Report(data collector.SystemData)
}

type JSONReporter struct{}

func (r JSONReporter) Report(data collector.SystemData) {
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error marshaling JSON: %v\n", err)
		return
	}
	fmt.Fprintln(os.Stdout, string(b))
}
