package http

import (
	"encoding/json"
	"errors"
	"time"
)

type TaskDTO struct {
	Title       string
	Description string
}

func (t *TaskDTO) ValidateCreate() error {
	if t.Title == "" {
		return errors.New("Title is required")
	}
	if t.Description == "" {
		return errors.New("Description is required")
	}

	return nil
}

type TaskCompleteDTO struct {
	Completed bool
}

type TaskCompleteResponseDTO struct {
	TaskDTO
	TaskCompleteDTO
}

type TaskDeleteResponseDTO struct {
	ID int64
}

type ErrorDTO struct {
	Message string
	Time    time.Time
}

func NewErrorDTO(err error) *ErrorDTO {
	return &ErrorDTO{
		Message: err.Error(),
		Time:    time.Now(),
	}
}

func (e *ErrorDTO) ToString() string {
	bytes, err := json.MarshalIndent(e, "", "    ")
	if err != nil {
		panic(err)
	}

	return string(bytes)
}
