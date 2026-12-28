package rados

import (
	"errors"
	"slices"
	"testing"
)

func TestCompoundErrors(t *testing.T) {
	a, b, c := errors.New("overall"), errors.New("first"), errors.New("second")
	e := OperationError{kind: writeOp, OpError: a, StepErrors: map[int]error{11: c, 2: b}}
	if e.Error() != "write operation error: op=overall, Step#2=first, Step#11=second" || !slices.Equal(e.Unwrap(), []error{a, b, c}) || !errors.Is(e, c) {
		t.Fatal(e)
	}
	e.kind = readOp
	e.OpError = nil
	if e.Error() != "read operation error: Step#2=first, Step#11=second" || errors.Is(e, a) {
		t.Fatal(e)
	}
}

func TestOperationMasks(t *testing.T) {
	if OpFlagFailOk|OpFlagFAdviseFUA != 0x82 || OperationFullTry|OperationReturnVec != 0x440 || AllocHintSequentialRead|AllocHintIncompressible != 0x204 {
		t.Fatal("wrong librados flag bits")
	}
}
