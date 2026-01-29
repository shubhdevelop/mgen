package errors

// Re-export from shared library
import shared "github.com/shubhamdevelop/shared-libs/errors"

// Re-export all types and functions
type AppError = shared.AppError

var (
	IsRetryable = shared.IsRetryable
)

// Re-export error constructors

var NewBAD_REQUEST = shared.NewBAD_REQUEST

var NewCONFLICT = shared.NewCONFLICT

var NewFORBIDDEN = shared.NewFORBIDDEN

var NewINTERNAL = shared.NewINTERNAL

var NewNOT_FOUND = shared.NewNOT_FOUND

var NewUNAUTHORIZED = shared.NewUNAUTHORIZED

