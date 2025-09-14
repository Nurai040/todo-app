package backend

import "sync"

type TaskService struct {
	mu      sync.Mutex
	storage *Storage
	tasks   []Task
}

func NewTaskService(storage *Storage) *TaskService {
	tasks, _ := storage.Load()
	return &TaskService{storage: storage, tasks: tasks}
}

func (s *TaskService) List() []Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tasks
}

func (s *TaskService) Add(text string) ([]Task, error) {
	if len(text) == 0 {
		return nil, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	t := NewTask(text)
	s.tasks = append([]Task{t}, s.tasks...)
	_ = s.storage.Save(s.tasks)
	return s.tasks, nil
}

func (s *TaskService) Delete(id string) ([]Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	newTasks := make([]Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		if t.ID != id {
			newTasks = append(newTasks, t)
		}
	}
	s.tasks = newTasks
	_ = s.storage.Save(s.tasks)
	return s.tasks, nil
}

func (s *TaskService) Toggle(id string) ([]Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks[i].Done = !s.tasks[i].Done
			break
		}
	}
	_ = s.storage.Save(s.tasks)
	return s.tasks, nil
}
