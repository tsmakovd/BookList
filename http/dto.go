package http

import (
	"encoding/json"
	"errors"
	"time"
)

type CompleteBookDTO struct {
	Complete bool
}

type BookDTO struct {
	Title  string
	Author string
	Pages  int
}

type ErrorDTO struct {
	Message string
	Time    time.Time
}

func NewErrDTO(err error) ErrorDTO {
	return ErrorDTO{
		Message: err.Error(),
		Time:    time.Now(),
	}
}

func (e ErrorDTO) ToString() string {
	b, err := json.MarshalIndent(e, "", "   ")
	if err != nil {
		panic(err)
	}

	return string(b)
}

func (b BookDTO) ValidateForCreate() error {
	if b.Author == "" {
		return errors.New("author is empty")
	}

	if b.Pages == 0 {
		return errors.New("pages can't be 0")
	}

	if b.Title == "" {
		return errors.New("title is empty")
	}

	return nil

}
