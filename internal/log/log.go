// Package log dispatches optional compatibility diagnostics.
package log

import "sync/atomic"

type callback func(string, ...interface{})

// Sink allows concurrent replacement, including from within a callback.
type Sink struct {
	handler atomic.Pointer[callback]
}

// Set replaces the callback. A nil callback silences this sink.
func (s *Sink) Set(f callback) { s.handler.Store(&f) }

// Printf dispatches a message synchronously if a callback is installed.
func (s *Sink) Printf(format string, args ...interface{}) {
	if f := s.handler.Load(); f != nil && *f != nil {
		(*f)(format, args...)
	}
}

// Warn and Debug default to silent.
var Warn, Debug Sink
