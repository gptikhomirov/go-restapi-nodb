package todo

type List struct {
	tasks map[int64]Task
}

func NewList() *List {
	return &List{
		tasks: make(map[int64]Task),
	}
}

func (l *List) AddTask(task Task) error {
	if _, ok := l.tasks[task.ID]; ok {
		return ErrorTaskAlreadyExists
	}

	l.tasks[task.ID] = task

	return nil
}

func (l *List) GetTask(id int64) (Task, error) {
	task, ok := l.tasks[id]
	if !ok {
		return Task{}, ErrorTaskNotFound
	}

	return task, nil
}

func (l *List) ListTasks() map[int64]Task {
	temp := make(map[int64]Task, len(l.tasks))

	for k, v := range l.tasks {
		temp[k] = v
	}

	return temp
}

func (l *List) ListUncompletedTasks() map[int64]Task {
	temp := make(map[int64]Task, len(l.tasks))

	for k, v := range l.tasks {
		if !v.IsCompleted {
			temp[k] = v
		}
	}

	return temp
}

func (l *List) CompleteTask(ID int64, isCompleted bool) (*Task, error) {
	task, ok := l.tasks[ID]
	if !ok {
		return nil, ErrorTaskNotFound
	}

	task.Complete(isCompleted)

	l.tasks[ID] = task

	return &task, nil
}

func (l *List) DeleteTask(ID int64) error {
	_, ok := l.tasks[ID]
	if !ok {
		return ErrorTaskNotFound
	}

	delete(l.tasks, ID)

	return nil
}
