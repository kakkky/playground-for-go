package domain

import (
	"errors"
	"fmt"
	"go/format"
	"strings"
)

const MaxSourceBytes = 64 << 10

var (
	ErrEmptySource    = errors.New("source is empty")
	ErrSourceTooLarge = errors.New("source is too large")
)

type FormatError struct {
	Message string
}

func (e *FormatError) Error() string { return e.Message }

type Source struct {
	code string
}

func NewSource(code string) (Source, error) {
	if strings.TrimSpace(code) == "" {
		return Source{}, ErrEmptySource
	}
	if len(code) > MaxSourceBytes {
		return Source{}, ErrSourceTooLarge
	}
	return Source{code: code}, nil
}

func (s Source) String() string { return s.code }

func (s Source) Format() (Source, error) {
	formatted, err := format.Source([]byte(s.code))
	if err != nil {
		// go/format has no file name, so prefix prog.go to match build errors
		return Source{}, &FormatError{Message: fmt.Sprintf("prog.go:%s", err)}
	}
	return Source{code: string(formatted)}, nil
}
