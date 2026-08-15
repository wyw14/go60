package part

import "errors"

var ErrInvalid = errors.New("invalid uploadparts value")

func Validate(e UploadPart) error {
	if e.ID == "" { return ErrInvalid }
	if e.Priority <= 0 { return ErrInvalid }
	return nil
}
