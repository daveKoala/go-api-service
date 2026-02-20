package users

import "sync"

type Store struct {
	mu     sync.RWMutex
	nextID int64
	data   map[int64]User
}

func NewStore() *Store {
	return &Store{
		nextID: 1,
		data:   make(map[int64]User),
	}
}

func (s *Store) Create(name, email string, age int) User {
	s.mu.Lock()
	defer s.mu.Unlock()

	user := User{
		ID:    s.nextID,
		Name:  name,
		Email: email,
		Age:   age,
	}
	s.data[user.ID] = user
	s.nextID++
	return user
}

func (s *Store) GetByID(id int64) (User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, ok := s.data[id]
	return user, ok
}

func (s *Store) DeleteByID(id int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.data[id]; !ok {
		return false
	}

	delete(s.data, id)
	return true
}
