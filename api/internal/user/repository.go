package user

import (
	"context"

	"gorm.io/gorm"
)

type Repository interface {
	FindByID(ctx context.Context, id uint) (*User, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	Create(ctx context.Context, entity *User) (*User, error)
	UpdatePassword(ctx context.Context, id uint, hashedPassword string) error
	UpdateEmail(ctx context.Context, id uint, newEmail string) error
	UpdateMe(ctx context.Context, id uint, updates map[string]any) error
}

type gormRepo struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository { return &gormRepo{db: db} }

func (r *gormRepo) FindByID(ctx context.Context, id uint) (*User, error) {
	var user User

	result := r.db.WithContext(ctx).Where("id = ?", id).First(&user)

	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}

func (r *gormRepo) FindByEmail(ctx context.Context, email string) (*User, error) {
	var user User

	result := r.db.WithContext(ctx).Where("email = ?", email).First(&user)

	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}

func (r *gormRepo) Create(ctx context.Context, u *User) (*User, error) {
	if err := r.db.WithContext(ctx).Create(u).Error; err != nil {
		return nil, err
	}
	return u, nil
}

func (r *gormRepo) UpdatePassword(ctx context.Context, id uint, hashedPassword string) error {
	return r.db.WithContext(ctx).
		Model(&User{}).
		Where("id = ?", id).
		Update("password", hashedPassword).Error
}

func (r *gormRepo) UpdateEmail(ctx context.Context, id uint, newEmail string) error {
	return r.db.WithContext(ctx).Model(&User{}).Where("id = ?", id).Update("email", newEmail).Error
}

func (r *gormRepo) UpdateMe(ctx context.Context, id uint, updates map[string]any) error {
	return r.db.WithContext(ctx).Model(&User{}).Where("id = ?", id).Updates(updates).Error
}
