package access

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

var ErrMembershipNotFound = errors.New("membership not found")

type GormRoleResolver struct {
	db *gorm.DB
}

func NewGormRoleResolver(db *gorm.DB) *GormRoleResolver {
	return &GormRoleResolver{db: db}
}

type projectMemberRow struct {
	Role string `gorm:"column:role"`
}

func (projectMemberRow) TableName() string {
	return "project_members"
}

func (r *GormRoleResolver) GetUserRoleInProject(ctx context.Context, userID uint, projectID uint) (Role, error) {
	var row projectMemberRow

	err := r.db.WithContext(ctx).
		Select("role").
		Where("user_id = ? AND project_id = ?", userID, projectID).
		First(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", ErrMembershipNotFound
		}
		return "", err
	}

	return Role(row.Role), nil
}
