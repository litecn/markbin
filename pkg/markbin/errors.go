package markbin

import "errors"

// 预定义错误
var (
	// 文件级错误
	ErrInvalidMagic     = errors.New("invalid magic number")
	ErrVersionMismatch  = errors.New("unsupported version")
	ErrChecksumMismatch = errors.New("checksum verification failed")
	ErrCorruptedFile    = errors.New("file appears to be corrupted")

	// 加密相关错误
	ErrDecryptionFailed = errors.New("decryption failed")
	ErrInvalidPassword  = errors.New("invalid password")
	ErrMissingPassword  = errors.New("password required for encrypted file")

	// 数据解析错误
	ErrInvalidBlock  = errors.New("invalid block format")
	ErrInvalidType   = errors.New("invalid block type")
	ErrTruncatedData = errors.New("truncated block data")

	// IO 错误
	ErrWriteFailed = errors.New("write operation failed")
	ErrReadFailed  = errors.New("read operation failed")
)

// ErrorType 错误类型
type ErrorType int

const (
	ErrorTypeNone ErrorType = iota
	ErrorTypeIO
	ErrorTypeParse
	ErrorTypeEncrypt
	ErrorTypeValidate
)

// Error 错误结构
type Error struct {
	Code     int       `json:"code"`
	Type     ErrorType `json:"type"`
	Message  string    `json:"message"`
	BlockIdx int       `json:"block_index,omitempty"`
	Offset   uint64    `json:"offset,omitempty"`
	Cause    error     `json:"cause,omitempty"`
}

func (e *Error) Error() string {
	if e.Cause != nil {
		return e.Message + ": " + e.Cause.Error()
	}
	return e.Message
}

func (e *Error) Unwrap() error {
	return e.Cause
}
