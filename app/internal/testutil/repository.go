package testutil

import (
	"context"
	"gate_ws/app/internal/models"
)

type TestRepository struct {
	CreateUserFunc         func(ctx context.Context, username, password string, role models.Role) (int, error)
	VerifyUserFunc         func(ctx context.Context, username, password string) (int, *models.Role, error)
	ChangeUserPasswordFunc func(ctx context.Context, username, password string) error
	CloseFunc              func() error
}

func (m *TestRepository) CreateUser(ctx context.Context, username, password string, role models.Role) (int, error) {
	if m.CreateUserFunc != nil {
		return m.CreateUserFunc(ctx, username, password, role)
	}
	return 0, nil
}

func (m *TestRepository) VerifyUser(ctx context.Context, username, password string) (int, *models.Role, error) {
	if m.VerifyUserFunc != nil {
		return m.VerifyUserFunc(ctx, username, password)
	}
	return 0, nil, nil
}

func (m *TestRepository) ChangeUserPassword(ctx context.Context, username, password string) error {
	if m.ChangeUserPasswordFunc != nil {
		return m.ChangeUserPasswordFunc(ctx, username, password)
	}
	return nil
}

func (m *TestRepository) Close() error {
	if m.CloseFunc != nil {
		return m.CloseFunc()
	}
	return nil
}

type RepositoryBuilder struct {
	repo *TestRepository
}

func NewRepositoryBuilder() *RepositoryBuilder {
	return &RepositoryBuilder{repo: &TestRepository{}}
}

func (b *RepositoryBuilder) WithCreateUserSuccess(userID int) *RepositoryBuilder {
	b.repo.CreateUserFunc = func(ctx context.Context, username, password string, role models.Role) (int, error) {
		return userID, nil
	}
	return b
}

func (b *RepositoryBuilder) WithCreateUserError(err error) *RepositoryBuilder {
	b.repo.CreateUserFunc = func(ctx context.Context, username, password string, role models.Role) (int, error) {
		return 0, err
	}
	return b
}

func (b *RepositoryBuilder) WithVerifyUserSuccess(userID int) *RepositoryBuilder {
	defaultRole := models.RoleUser
	b.repo.VerifyUserFunc = func(ctx context.Context, username, password string) (int, *models.Role, error) {
		return userID, &defaultRole, nil
	}
	return b
}

func (b *RepositoryBuilder) WithVerifyUserAdminSuccess(userID int) *RepositoryBuilder {
	adminRole := models.RoleAdmin
	b.repo.VerifyUserFunc = func(ctx context.Context, username, password string) (int, *models.Role, error) {
		return userID, &adminRole, nil
	}
	return b
}

func (b *RepositoryBuilder) WithVerifyUserError(err error) *RepositoryBuilder {
	defaultRole := models.RoleUser
	b.repo.VerifyUserFunc = func(ctx context.Context, username, password string) (int, *models.Role, error) {
		return 0, &defaultRole, err
	}
	return b
}

func (b *RepositoryBuilder) WithChangeUserPasswordSuccess(userID int) *RepositoryBuilder {
	b.repo.ChangeUserPasswordFunc = func(ctx context.Context, username, password string) error {
		return nil
	}
	return b
}

func (b *RepositoryBuilder) WithChangeUserPasswordError(err error) *RepositoryBuilder {
	b.repo.ChangeUserPasswordFunc = func(ctx context.Context, username, password string) error {
		return err
	}
	return b
}

func (b *RepositoryBuilder) WithCloseSuccess() *RepositoryBuilder {
	b.repo.CloseFunc = func() error {
		return nil
	}
	return b
}

func (b *RepositoryBuilder) WithCloseError(err error) *RepositoryBuilder {
	b.repo.CloseFunc = func() error {
		return err
	}
	return b
}

func (b *RepositoryBuilder) Build() *TestRepository {
	return b.repo
}
