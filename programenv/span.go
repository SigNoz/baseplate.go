package programenv

// Span is what a program that runs on a span reads. Each field holds what
// the traces table stores in the column its expr tag names.
type Span struct {
	Name             string `expr:"name"`
	KindString       string `expr:"kind_string"` // Server, not SPAN_KIND_SERVER.
	DurationNano     uint64 `expr:"duration_nano"`
	StatusCodeString string `expr:"status_code_string"`
	TraceID          string `expr:"trace_id"`
	SpanID           string `expr:"span_id"`
	ParentSpanID     string `expr:"parent_span_id"`
	TraceState       string `expr:"trace_state"`

	HasError           bool   `expr:"has_error"`
	ResponseStatusCode string `expr:"response_status_code"`
	HTTPURL            string `expr:"http_url"`
	HTTPMethod         string `expr:"http_method"`
	HTTPHost           string `expr:"http_host"`
	DBName             string `expr:"db_name"`
	DBOperation        string `expr:"db_operation"`
	ExternalHTTPURL    string `expr:"external_http_url"`
	ExternalHTTPMethod string `expr:"external_http_method"`

	Attributes map[string]any `expr:"attributes"`
	Resource   map[string]any `expr:"resource"`
}
