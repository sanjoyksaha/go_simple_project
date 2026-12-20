package user

import (
	"context"
	"errors"
)

var defaultUsers = []User{
	{ID: 1, Name: "Jhon", Age: 30},
	{ID: 2, Name: "Melisa", Age: 30},
	{ID: 3, Name: "Chelsa", Age: 30},
}

type Repository interface {
	Create(ctx context.Context, user User) ([]User, error)
	GetByID(ctx context.Context, id int) (User, error)
	GetAll(ctx context.Context) ([]User, error)
}

type StaticRepository struct {
	users []User
}

func NewStaticRepository() *StaticRepository {
	return &StaticRepository{
		users: defaultUsers,
	}
}

func (r *StaticRepository) Create(ctx context.Context, user User) ([]User, error) {
	r.users = append(r.users, user)

	return r.users, nil
}

func (r *StaticRepository) GetByID(ctx context.Context, id int) (User, error) {
	for _, user := range r.users {
		if user.ID == id {
			return user, nil
		}
	}
	return User{}, errors.New("user not found")
}

func (r *StaticRepository) GetAll(ctx context.Context) ([]User, error) {
	return r.users, nil
}
