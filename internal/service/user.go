package service

import (
	"github.com/gunturdwiap/tempe/internal/model"
	"github.com/gunturdwiap/tempe/internal/store"
)

type UserService struct {
	us *store.UserStore
}

func NewUser(us *store.UserStore) *UserService {
	return &UserService{us: us}
}

func (s *UserService) Register() (*model.User, error) {
	return nil, nil
}
