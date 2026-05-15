package project

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

type Repository interface {
	FindProjectByID(ctx context.Context, projectID uint) (*Project, error)
	FindAllProjects(ctx context.Context, userID uint) ([]Project, error)
	CreateProjectWithOwner(ctx context.Context, userID uint, name string) (*Project, error)
	UpdateProject(ctx context.Context, projectID uint, newName string) error
	DeleteProject(ctx context.Context, projectID uint) error
	FindMembers(ctx context.Context, projectID uint) ([]ProjectMember, error)
	GetMemberByUser(ctx context.Context, projectID, userID uint) (*ProjectMember, error)
	CreateInvitation(ctx context.Context, invite *ProjectInvitation) error
	AcceptProjectInvitation(ctx context.Context, token string, userID uint) (*ProjectMember, error)
	UpdateMember(ctx context.Context, entity *ProjectMember) (*ProjectMember, error)
	DeleteMember(ctx context.Context, projectID, userID uint) error
	FindEnvironments(ctx context.Context, projectID uint) ([]ProjectEnvironment, error)
	CreateEnvironment(ctx context.Context, entity *ProjectEnvironment) (*ProjectEnvironment, error)
	UpdateEnvironment(ctx context.Context, entity *ProjectEnvironment) (*ProjectEnvironment, error)
	DeleteEnvironment(ctx context.Context, projectID, envID uint) error
	FindVariables(ctx context.Context, projectID uint) ([]ProjectVariable, error)
	CreateVariable(ctx context.Context, entity *ProjectVariable) (*ProjectVariable, error)
	UpdateVariable(ctx context.Context, entity *ProjectVariable) (*ProjectVariable, error)
	DeleteVariable(ctx context.Context, projectID, varID uint) error
	FindFunctions(ctx context.Context, projectID uint) ([]ProjectFunction, error)
	CreateFunction(ctx context.Context, entity *ProjectFunction) (*ProjectFunction, error)
	UpdateFunction(ctx context.Context, entity *ProjectFunction) (*ProjectFunction, error)
	DeleteFunction(ctx context.Context, projectID, fnID uint) error
}

type gormRepo struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository { return &gormRepo{db: db} }

func (r *gormRepo) FindProjectByID(ctx context.Context, projectID uint) (*Project, error) {
	var project Project

	result := r.db.WithContext(ctx).Where("id = ?", projectID).First(&project)

	if result.Error != nil {
		return nil, result.Error
	}

	return &project, nil
}

func (r *gormRepo) FindAllProjects(ctx context.Context, userID uint) ([]Project, error) {
	var projects []Project

	result := r.db.WithContext(ctx).Joins("JOIN project_members ON project_members.project_id = projects.id").Where("project_members.user_id = ?", userID).Find(&projects)

	if result.Error != nil {
		return nil, result.Error
	}

	return projects, nil
}

func (r *gormRepo) CreateProjectWithOwner(ctx context.Context, userID uint, name string) (*Project, error) {
	var project *Project

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		p := &Project{
			Name:    name,
			OwnerID: userID,
		}

		if err := tx.Create(p).Error; err != nil {
			return err
		}

		member := &ProjectMember{
			ProjectID: p.ID,
			UserID:    userID,
			Role:      "owner",
		}

		if err := tx.Create(member).Error; err != nil {
			return err
		}

		project = p
		return nil
	})

	return project, err
}

func (r *gormRepo) UpdateProject(ctx context.Context, projectID uint, newName string) error {
	return r.db.WithContext(ctx).Where("id = ?", projectID).Update("name", newName).Error
}

func (r *gormRepo) DeleteProject(ctx context.Context, projectID uint) error {
	return r.db.WithContext(ctx).Delete(&Project{}, projectID).Error
}

func (r *gormRepo) FindMembers(ctx context.Context, projectID uint) ([]ProjectMember, error) {
	var members []ProjectMember

	result := r.db.WithContext(ctx).Preload("User").Where("project_id = ?", projectID).Find(&members)

	if result.Error != nil {
		return nil, result.Error
	}

	return members, nil
}

func (r *gormRepo) AcceptProjectInvitation(ctx context.Context, token string, userID uint) (*ProjectMember, error) {
	var member *ProjectMember

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		// 1. Find invitation
		var invite ProjectInvitation
		if err := tx.
			Where("token = ?", token).
			First(&invite).Error; err != nil {
			return err
		}

		// 2. Validate invitation
		if invite.Status != "pending" {
			return errors.New("invitation is not pending")
		}

		if time.Now().After(invite.ExpiresAt) {
			return errors.New("invitation expired")
		}

		// 3. Create project member
		pm := &ProjectMember{
			ProjectID: invite.ProjectID,
			UserID:    userID,
			Role:      invite.Role,
			InvitedBy: invite.InvitedBy,
			JoinedAt:  time.Now(),
		}

		if err := tx.Create(pm).Error; err != nil {
			return err
		}

		// 4. Update invitation status
		if err := tx.Model(&invite).
			Update("status", "accepted").Error; err != nil {
			return err
		}

		member = pm
		return nil
	})

	if err != nil {
		return nil, err
	}

	return member, nil
}

func (r *gormRepo) GetMemberByUser(ctx context.Context, projectID, userID uint) (*ProjectMember, error) {
	var member ProjectMember

	err := r.db.WithContext(ctx).
		Where("project_id = ? AND user_id = ?", projectID, userID).
		First(&member).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // 👈 hide GORM detail
		}
		return nil, err
	}

	return &member, nil
}

func (r *gormRepo) CreateInvitation(ctx context.Context, invite *ProjectInvitation) error {
	return r.db.WithContext(ctx).Create(invite).Error
}

func (r *gormRepo) UpdateMember(ctx context.Context, entity *ProjectMember) (*ProjectMember, error) {

	return nil, nil
}

func (r *gormRepo) DeleteMember(ctx context.Context, projectID, userID uint) error {
	return nil
}

func (r *gormRepo) FindEnvironments(ctx context.Context, projectID uint) ([]ProjectEnvironment, error) {

	return nil, nil
}

func (r *gormRepo) CreateEnvironment(ctx context.Context, entity *ProjectEnvironment) (*ProjectEnvironment, error) {

	return nil, nil
}

func (r *gormRepo) UpdateEnvironment(ctx context.Context, entity *ProjectEnvironment) (*ProjectEnvironment, error) {

	return nil, nil
}

func (r *gormRepo) DeleteEnvironment(ctx context.Context, projectID, envID uint) error {
	return nil
}

func (r *gormRepo) FindVariables(ctx context.Context, projectID uint) ([]ProjectVariable, error) {

	return nil, nil
}

func (r *gormRepo) CreateVariable(ctx context.Context, entity *ProjectVariable) (*ProjectVariable, error) {

	return nil, nil
}

func (r *gormRepo) UpdateVariable(ctx context.Context, entity *ProjectVariable) (*ProjectVariable, error) {

	return nil, nil
}

func (r *gormRepo) DeleteVariable(ctx context.Context, projectID, varID uint) error {
	return nil
}

func (r *gormRepo) FindFunctions(ctx context.Context, projectID uint) ([]ProjectFunction, error) {

	return nil, nil
}

func (r *gormRepo) CreateFunction(ctx context.Context, entity *ProjectFunction) (*ProjectFunction, error) {

	return nil, nil
}

func (r *gormRepo) UpdateFunction(ctx context.Context, entity *ProjectFunction) (*ProjectFunction, error) {

	return nil, nil
}

func (r *gormRepo) DeleteFunction(ctx context.Context, projectID, fnID uint) error {
	return nil
}
