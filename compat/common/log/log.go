// Package log configures process-wide diagnostics for compatibility packages.
// Handlers run synchronously and may be called concurrently. Logging is off
// by default. Pass nil to disable a handler.
package log

import "github.com/JSYoo5B/ceph-client-go/internal/log"

// SetWarnf installs a printf-style warning handler.
func SetWarnf(f func(format string, v ...interface{})) { log.Warn.Set(f) }

// SetDebugf installs a printf-style debug handler.
func SetDebugf(f func(format string, v ...interface{})) { log.Debug.Set(f) }
