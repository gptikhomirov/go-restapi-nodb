package todo

import (
	"log"
	"sync"
)

type List struct {
	tasks map[int64]Task
	mtx   sync.RWMutex
}

func NewList() *List {
	return &List{
		tasks: make(map[int64]Task),
	}
}

func (l *List) AddTask(task Task) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	if _, ok := l.tasks[task.ID]; ok { // shared read
		return ErrorTaskAlreadyExists
	}

	l.tasks[task.ID] = task // shared write

	return nil
}

func (l *List) GetTask(id int64) (Task, error) {
	l.mtx.RLock()
	defer l.mtx.RUnlock()

	task, ok := l.tasks[id] // shared read
	if !ok {
		return Task{}, ErrorTaskNotFound
	}

	return task, nil
}

func (l *List) ListTasks() map[int64]Task {
	l.mtx.RLock()
	defer l.mtx.RUnlock()

	temp := make(map[int64]Task, len(l.tasks)) // shared read

	for k, v := range l.tasks {
		temp[k] = v
	}

	return temp
}

func (l *List) ListUncompletedTasks() map[int64]Task {
	l.mtx.RLock()
	defer l.mtx.RUnlock()

	temp := make(map[int64]Task, len(l.tasks)) // shared read

	for k, v := range l.tasks {
		if !v.IsCompleted {
			temp[k] = v
		}
	}

	return temp
}

func (l *List) CompleteTask(ID int64, isCompleted bool) (*Task, error) {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	task, ok := l.tasks[ID] // shared read
	if !ok {
		return nil, ErrorTaskNotFound
	}

	log.Println(ID, isCompleted)
	task.Complete(isCompleted)

	l.tasks[ID] = task // shared write

	return &task, nil
}

func (l *List) DeleteTask(ID int64) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	if _, ok := l.tasks[ID]; !ok { // shared read
		return ErrorTaskNotFound
	}

	delete(l.tasks, ID) // shared write

	return nil
}
