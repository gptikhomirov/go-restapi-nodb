package todo

type List struct {
	tasks map[string]Task
}

func NewList() *List {
	return &List{
		tasks: make(map[string]Task),
	}
}

func (l *List) AddTask(task Task) error {
	if _, ok := l.tasks[task.Title]; ok {
		return ErrorTaskAlreadyExists
	}

	l.tasks[task.Title] = task

	return nil
}

func (l *List) ListTasks() map[string]Task {
	temp := make(map[string]Task, len(l.tasks))

	for k, v := range l.tasks {
		temp[k] = v
	}

	return temp
}

func (l *List) ListNotCompletedTasks() map[string]Task {
	temp := make(map[string]Task, len(l.tasks))

	for k, v := range l.tasks {
		if !v.IsCompleted {
			temp[k] = v
		}
	}

	return temp
}

func (l *List) CompleteTask(title string) error {
	task, ok := l.tasks[title]
	if !ok {
		return ErrorTaskNotFound
	}

	task.Complete()

	l.tasks[title] = task

	return nil
}

func (l *List) DeleteTask(title string) error {
	_, ok := l.tasks[title]
	if !ok {
		return ErrorTaskNotFound
	}

	delete(l.tasks, title)

	return nil
}
