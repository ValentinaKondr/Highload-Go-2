package services

import (
	"errors"
	"go-microservice/models"
	"sync"
)

type UserService struct {
	users  map[int]*models.User
	mu     sync.RWMutex
	nextID int
}

func NewUserService() *UserService {
	return &UserService{
		users:  make(map[int]*models.User),
		nextID: 1,
	}
}

func (s *UserService) GetAll() []models.User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users := make([]models.User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, *user)
	}
	return users
}

// GetByID возвращает пользователя по ID
func (s *UserService) GetByID(id int) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

// Create создает нового пользователя
func (s *UserService) Create(user models.User) *models.User {
	s.mu.Lock()
	defer s.mu.Unlock()

	user.ID = s.nextID
	s.nextID++

	// Создаем копию для хранения
	userCopy := user
	s.users[user.ID] = &userCopy

	return &userCopy
}

// Update обновляет данные пользователя
func (s *UserService) Update(id int, user models.User) (*models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	existingUser, exists := s.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}

	user.ID = id
	*existingUser = user
	return existingUser, nil
}

// Delete удаляет пользователя
func (s *UserService) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[id]; !exists {
		return errors.New("user not found")
	}

	delete(s.users, id)
	return nil
}
