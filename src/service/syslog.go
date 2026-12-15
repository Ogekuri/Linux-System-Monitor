package service

import (
	"fmt"
	"io"
	"log/syslog"
	"os"
	"strings"
	"sync"
	"time"
)

// Logger writes service lifecycle events to Linux syslog with structured fallback output.
// @brief Provide thread-safe syslog and structured fallback logging.
// @details Connects via log/syslog when enabled and falls back cleanly to a structured writer when disabled or unreachable.
// @satisfies CTN-014 DES-105 DES-111 REQ-063
type Logger struct {
	mu       sync.Mutex
	writer   *syslog.Writer
	fallback io.Writer
	tag      string
	enabled  bool
}

// ParseFacility maps a canonical syslog facility name to a syslog.Priority constant.
// @brief Convert a facility name to syslog.Priority.
// @details Supports daemon, user, and local0 through local7. Complexity: O(1).
// @param name Canonical facility name string.
// @return Matching syslog.Priority or a validation error.
// @satisfies DES-111 REQ-055
func ParseFacility(name string) (syslog.Priority, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "daemon":
		return syslog.LOG_DAEMON, nil
	case "user":
		return syslog.LOG_USER, nil
	case "local0":
		return syslog.LOG_LOCAL0, nil
	case "local1":
		return syslog.LOG_LOCAL1, nil
	case "local2":
		return syslog.LOG_LOCAL2, nil
	case "local3":
		return syslog.LOG_LOCAL3, nil
	case "local4":
		return syslog.LOG_LOCAL4, nil
	case "local5":
		return syslog.LOG_LOCAL5, nil
	case "local6":
		return syslog.LOG_LOCAL6, nil
	case "local7":
		return syslog.LOG_LOCAL7, nil
	default:
		return 0, fmt.Errorf("unsupported syslog facility: %q", name)
	}
}

// NewLogger initializes a Logger backed by syslog when enabled and available, or fallback otherwise.
// @brief Construct a service Logger with syslog and fallback support.
// @details Never fails on unavailable syslog sockets; logs a structured fallback notice instead.
// @param enabled Whether syslog output is requested.
// @param tag Syslog identifier tag (defaults to "systemmonitor" if empty).
// @param facility Canonical facility name (daemon, user, local0..local7).
// @param fallback Fallback io.Writer used when syslog is disabled or unavailable (defaults to os.Stderr).
// @return Initialized Logger pointer.
// @satisfies DES-111 REQ-055 REQ-063
func NewLogger(enabled bool, tag, facility string, fallback io.Writer) *Logger {
	if strings.TrimSpace(tag) == "" {
		tag = "systemmonitor"
	}
	if fallback == nil {
		fallback = os.Stderr
	}
	l := &Logger{
		fallback: fallback,
		tag:      tag,
		enabled:  enabled,
	}
	if !enabled {
		return l
	}
	prio, err := ParseFacility(facility)
	if err != nil {
		l.writeFallback("WARNING", fmt.Sprintf("invalid syslog facility %q (%v); falling back to stderr", facility, err))
		return l
	}
	w, err := syslog.New(prio|syslog.LOG_INFO, tag)
	if err != nil {
		l.writeFallback("WARNING", fmt.Sprintf("syslog unavailable (%v); falling back to structured stderr logging", err))
		return l
	}
	l.writer = w
	return l
}

// UsingSyslog reports whether the logger currently writes to an active syslog connection.
// @brief Check if syslog transport is active.
// @details Thread-safe read under mutex.
// @return True when connected to syslog, false when using fallback writer.
// @satisfies DES-111
func (l *Logger) UsingSyslog() bool {
	if l == nil {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.writer != nil
}

// Info logs an informational lifecycle event.
// @brief Emit an INFO log record.
// @details Writes to syslog when active, falling back to structured output on write failure.
// @param format Printf-style format string.
// @param args Format arguments.
// @satisfies DES-111 REQ-063
func (l *Logger) Info(format string, args ...any) {
	l.log("INFO", format, args...)
}

// Warning logs a warning lifecycle event.
// @brief Emit a WARNING log record.
// @details Writes to syslog when active, falling back to structured output on write failure.
// @param format Printf-style format string.
// @param args Format arguments.
// @satisfies DES-111 REQ-063
func (l *Logger) Warning(format string, args ...any) {
	l.log("WARNING", format, args...)
}

// Error logs an error lifecycle event.
// @brief Emit an ERROR log record.
// @details Writes to syslog when active, falling back to structured output on write failure.
// @param format Printf-style format string.
// @param args Format arguments.
// @satisfies DES-111 REQ-063
func (l *Logger) Error(format string, args ...any) {
	l.log("ERROR", format, args...)
}

// Close closes the underlying syslog connection if open.
// @brief Release syslog resources cleanly.
// @details Thread-safe and idempotent.
// @return Error from syslog.Writer.Close, if any.
// @satisfies DES-111 REQ-066 REQ-067
func (l *Logger) Close() error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.writer == nil {
		return nil
	}
	err := l.writer.Close()
	l.writer = nil
	return err
}

// @brief Dispatch one formatted message to syslog or fallback writer.
// @satisfies DES-111 REQ-063
func (l *Logger) log(level, format string, args ...any) {
	if l == nil {
		return
	}
	msg := fmt.Sprintf(format, args...)
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.writer != nil {
		var err error
		switch level {
		case "ERROR":
			err = l.writer.Err(msg)
		case "WARNING":
			err = l.writer.Warning(msg)
		default:
			err = l.writer.Info(msg)
		}
		if err == nil {
			return
		}
	}
	l.writeFallbackLocked(level, msg)
}

// @brief Write one structured fallback record acquiring the logger mutex.
// @satisfies DES-111
func (l *Logger) writeFallback(level, msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.writeFallbackLocked(level, msg)
}

// @brief Write one structured fallback record while holding l.mu.
// @satisfies DES-111
func (l *Logger) writeFallbackLocked(level, msg string) {
	if l.fallback == nil {
		return
	}
	_, _ = fmt.Fprintf(l.fallback, "%s [%s] %s %s\n", time.Now().UTC().Format(time.RFC3339), l.tag, level, msg)
}
