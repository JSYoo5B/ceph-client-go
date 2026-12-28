package rados

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

type opKind string

const (
	readOp  opKind = "read"
	writeOp opKind = "write"
)

// OperationError carries both a compound operation failure and failures of
// individual steps. Step numbers start at zero.
type OperationError struct {
	kind       opKind
	OpError    error
	StepErrors map[int]error
}

// Error lists the overall failure followed by steps in execution order.
func (e OperationError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s operation error: ", e.kind)
	sep := ""
	if e.OpError != nil {
		fmt.Fprintf(&b, "op=%s", e.OpError)
		sep = ", "
	}
	for _, i := range slices.Sorted(maps.Keys(e.StepErrors)) {
		fmt.Fprintf(&b, "%sStep#%d=%s", sep, i, e.StepErrors[i])
		sep = ", "
	}
	return b.String()
}

// Unwrap exposes the overall error first, then non-nil errors by step index.
func (e OperationError) Unwrap() []error {
	out := make([]error, 0, len(e.StepErrors)+1)
	if e.OpError != nil {
		out = append(out, e.OpError)
	}
	for _, i := range slices.Sorted(maps.Keys(e.StepErrors)) {
		if err := e.StepErrors[i]; err != nil {
			out = append(out, err)
		}
	}
	return out
}
