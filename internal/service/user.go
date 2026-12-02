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
	// TODO, insert user, insert permision, create new token, send email (maybe insert to jobs table, then separate worker poll it)
	return nil, nil
}
