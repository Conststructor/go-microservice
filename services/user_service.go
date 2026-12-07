package services

import (
	"sort"
	"sync"
	"sync/atomic"

	"go-microservice/models"
)

// потокобезопасное in-memory хранилище пользователей
type UserService struct {
	mu     sync.RWMutex
	users  map[int]models.User
	nextID atomic.Int64

	// для асинхронного логирования из goroutine
	onAudit func(action string, userID int)
}

func NewUserService(onAudit func(action string, userID int)) *UserService {
	return &UserService{
		users:   make(map[int]models.User),
		onAudit: onAudit,
	}
}

// возвращает всех пользователей отсортированных по ID
func (s *UserService) List() []models.User {
	s.mu.RLock()
	result := make([]models.User, 0, len(s.users))
	for _, u := range s.users {
		result = append(result, u)
	}
	s.mu.RUnlock()

	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

//  возвращает пользователя по ID
func (s *UserService) Get(id int) (models.User, bool) {
	s.mu.RLock()
	u, ok := s.users[id]
	s.mu.RUnlock()
	return u, ok
}

//  сохраняет нового пользователя с присвоенным ID
func (s *UserService) Create(u models.User) (models.User, error) {
	if err := u.Validate(); err != nil {
		return models.User{}, err
	}
	u.ID = int(s.nextID.Add(1))

	s.mu.Lock()
	s.users[u.ID] = u
	s.mu.Unlock()

	s.audit("CREATE", u.ID)
	return u, nil
}

//  обновляет данные существующего пользователя
func (s *UserService) Update(id int, u models.User) (models.User, error) {
	s.mu.Lock()
	if _, ok := s.users[id]; !ok {
		s.mu.Unlock()
		return models.User{}, models.ErrNotFound
	}
	u.ID = id
	if err := u.Validate(); err != nil {
		s.mu.Unlock()
		return models.User{}, err
	}
	s.users[id] = u
	s.mu.Unlock()

	s.audit("UPDATE", id)
	return u, nil
}

//  удаляет пользователя
func (s *UserService) Delete(id int) error {
	s.mu.Lock()
	_, ok := s.users[id]
	if !ok {
		s.mu.Unlock()
		return models.ErrNotFound
	}
	delete(s.users, id)
	s.mu.Unlock()

	s.audit("DELETE", id)
	return nil
}

//  количество пользователей для health/метрик
func (s *UserService) Count() int {
	s.mu.RLock()
	n := len(s.users)
	s.mu.RUnlock()
	return n
}

func (s *UserService) audit(action string, userID int) {
	if s.onAudit != nil {
		go s.onAudit(action, userID)
	}
}