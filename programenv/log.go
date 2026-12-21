package programenv

// Log is what a program that runs on a log record reads. Each field holds
// what the logs table stores in the column its expr tag names.
type Log struct {
	Body           string `expr:"body"`
	SeverityText   string `expr:"severity_text"`
	SeverityNumber uint8  `expr:"severity_number"`
	TraceID        string `expr:"trace_id"`
	SpanID         string `expr:"span_id"`
	ScopeName      string `expr:"scope_name"`

	Attributes map[string]any `expr:"attributes"`
	Resource   map[string]any `expr:"resource"`
}
