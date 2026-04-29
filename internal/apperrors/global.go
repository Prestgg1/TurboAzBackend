package apperrors

type Error int

const (
	ErrServer Error = iota
	ErrNotFound
	ErrConflict
	ErrBadRequest
)

func (e Error) Error() string {
	switch e {
	case ErrNotFound:
		return "record not found"
	case ErrConflict:
		return "record already exists"
	case ErrBadRequest:
		return "invalid data"
	default:
		return "internal server error"
	}
}
