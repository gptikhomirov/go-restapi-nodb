package todo

import "time"

type Task struct {
	ID          int64
	Title       string
	Description string
	IsCompleted bool

	CreatedAt   time.Time
	CompletedAt *time.Time
}

func NewTask(title, description string) Task {
	return Task{
		ID:          generateNextID(),
		Title:       title,
		Description: description,
		IsCompleted: false,

		CreatedAt:   time.Now(),
		CompletedAt: nil,
	}
}

func generateNextID() int64 {
	return time.Now().UnixMicro()
}

func (t *Task) Complete() {
	completedTime := time.Now()

	t.IsCompleted = true
	t.CompletedAt = &completedTime
}
