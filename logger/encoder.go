package logger

// Encoder selects the log output format.
type Encoder string

const (
	EncoderJSON    Encoder = "json"
	EncoderConsole Encoder = "console"
)
