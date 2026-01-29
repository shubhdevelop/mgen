package telemetry

// Re-export from shared library
import shared "github.com/shubhamdevelop/shared-libs/telemetry"

// Re-export all types and functions
type Telemetry = shared.Telemetry

var (
	Setup            = shared.Setup
	Close            = (*shared.Telemetry).Close
	MetricsHandler   = shared.MetricsHandler
	RecordHTTPMetrics = shared.RecordHTTPMetrics
	InFlightInc      = shared.InFlightInc
	InFlightDec      = shared.InFlightDec
)
