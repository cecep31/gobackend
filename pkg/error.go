package pkg

type Error struct {
	Status  int    `json:"-"`
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func (e *Error) Error() string {
	return e.Message
}

func EntityNotFound(m string) *Error {
	return &Error{Status: 404, Success: false, Message: m}
}

func BadRequest(m string) *Error {
	return &Error{Status: 400, Success: false, Message: m}
}

func Unexpected(m string) *Error {
	return &Error{Status: 500, Success: false, Message: m}
}

func CredentionProtect(m string) *Error {
	return &Error{Status: 403, Success: false, Message: m}
}
