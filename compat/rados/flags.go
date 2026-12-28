package rados

// OpFlags represents flags for an individual step.
type OpFlags uint

// Values match the Tentacle librados.h flags for an individual step.
const (
	OpFlagNone              OpFlags = 0
	OpFlagExcl              OpFlags = 1
	OpFlagFailOk            OpFlags = 2
	OpFlagFAdviseRandom     OpFlags = 4
	OpFlagFAdviseSequential OpFlags = 8
	OpFlagFAdviseWillNeed   OpFlags = 16
	OpFlagFAdviseDontNeed   OpFlags = 32
	OpFlagFAdviseNoCache    OpFlags = 64
	OpFlagFAdviseFUA        OpFlags = 128
)

// OperationFlags represents flags for a complete object operation.
type OperationFlags int

// Values match the Tentacle librados.h flags for a complete object operation.
const (
	OperationNoFlag           OperationFlags = 0
	OperationBalanceReads     OperationFlags = 1
	OperationLocalizeReads    OperationFlags = 2
	OperationOrderReadsWrites OperationFlags = 4
	OperationIgnoreCache      OperationFlags = 8
	OperationSkipRWLocks      OperationFlags = 16
	OperationIgnoreOverlay    OperationFlags = 32
	OperationFullTry          OperationFlags = 64
	OperationFullForce        OperationFlags = 128
	OperationIgnoreRedirect   OperationFlags = 256
	OperationOrderSnap        OperationFlags = 512
	OperationReturnVec        OperationFlags = 1024
)

// AllocHintFlags represents allocation and access pattern hints.
type AllocHintFlags uint32

// Values match the Tentacle librados.h allocation and access pattern hints.
const (
	AllocHintNoHint          AllocHintFlags = 0
	AllocHintSequentialWrite AllocHintFlags = 1
	AllocHintRandomWrite     AllocHintFlags = 2
	AllocHintSequentialRead  AllocHintFlags = 4
	AllocHintRandomRead      AllocHintFlags = 8
	AllocHintAppendOnly      AllocHintFlags = 16
	AllocHintImmutable       AllocHintFlags = 32
	AllocHintShortlived      AllocHintFlags = 64
	AllocHintLonglived       AllocHintFlags = 128
	AllocHintCompressible    AllocHintFlags = 256
	AllocHintIncompressible  AllocHintFlags = 512
)
