package za

import "time"

// Logger is a minimal logging interface used by za.
// Pass an implementation into DBConnection.Logger or DBConnection.Loggers to enable logging.
type Logger interface {
	Println(v ...any)
	Printf(format string, v ...any)
}

// Loggers configures per-channel loggers on a DBConnection.
// Any nil field is a no-op.
type Loggers struct {
	Error       Logger
	Debug       Logger
	SQL         Logger
	Performance Logger
}

type noopLogger struct{}

func (noopLogger) Println(v ...any)               {}
func (noopLogger) Printf(format string, v ...any) {}

var noopLog Logger = noopLogger{}

// nowUTC returns the current UTC timestamp formatted as "2006-01-02 15:04:05".
func nowUTC() string {
	return time.Now().UTC().Format("2006-01-02 15:04:05")
}
