package project

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jethbdev/speck-api/internal/access"
	"github.com/jethbdev/speck-api/internal/email"
)

type Service interface {
	ListProjects(ctx context.Context, userID uint) ([]Project, error)
	CreateProject(ctx context.Context, userID uint, req *CreateProjectRequest) (*Project, error)
	GetProject(ctx context.Context, projectID uint) (*Project, error)
	UpdateProject(ctx context.Context, projectID uint, payload *Project) (*Project, error)
	DeleteProject(ctx context.Context, projectID uint) error
	ListMembers(ctx context.Context, projectID uint) ([]ProjectMember, error)
	InviteMember(ctx context.Context, projectID uint, payload *ProjectMember) (*ProjectMember, error)
	AcceptProjectInvitation(ctx context.Context, req *AcceptProjectInvitationRequest) error
	UpdateMember(ctx context.Context, projectID, userID uint, payload *ProjectMember) (*ProjectMember, error)
	RemoveMember(ctx context.Context, projectID, userID uint) error
	ListEnvironments(ctx context.Context, projectID uint) ([]ProjectEnvironment, error)
	CreateEnvironment(ctx context.Context, projectID uint, payload *ProjectEnvironment) (*ProjectEnvironment, error)
	UpdateEnvironment(ctx context.Context, projectID, envID uint, payload *ProjectEnvironment) (*ProjectEnvironment, error)
	DeleteEnvironment(ctx context.Context, projectID, envID uint) error
	ListVariables(ctx context.Context, projectID uint) ([]ProjectVariable, error)
	CreateVariable(ctx context.Context, projectID uint, payload *ProjectVariable) (*ProjectVariable, error)
	UpdateVariable(ctx context.Context, projectID, varID uint, payload *ProjectVariable) (*ProjectVariable, error)
	DeleteVariable(ctx context.Context, projectID, varID uint) error
	ListFunctions(ctx context.Context, projectID uint) ([]ProjectFunction, error)
	CreateFunction(ctx context.Context, projectID uint, payload *ProjectFunction) (*ProjectFunction, error)
	UpdateFunction(ctx context.Context, projectID, fnID uint, payload *ProjectFunction) (*ProjectFunction, error)
	DeleteFunction(ctx context.Context, projectID, fnID uint) error
}

type service struct {
	repo         Repository
	roleResolver access.RoleResolver
	email        email.EmailSender
}

func NewService(repo Repository, roleResolver access.RoleResolver, email email.EmailSender) Service {
	return &service{repo: repo, roleResolver: roleResolver}
}

func (s *service) ListProjects(ctx context.Context, userID uint) ([]Project, error) {
	return s.repo.FindAllProjects(ctx, userID)
}

func (s *service) CreateProject(ctx context.Context, userID uint, req *CreateProjectRequest) (*Project, error) {
	return s.repo.CreateProjectWithOwner(ctx, userID, req.Name)
}

func (s *service) GetProject(ctx context.Context, projectID uint) (*Project, error) {
	return s.repo.FindProjectByID(ctx, projectID)
}

func (s *service) UpdateProject(ctx context.Context, projectID uint, payload *Project) (*Project, error) {
	return nil, nil
}

func (s *service) DeleteProject(ctx context.Context, projectID uint) error {
	var userID uint // TODO: wire authenticated user ID

	ok, err := access.CanUser(ctx, userID, projectID, access.PermProjectDelete, s.roleResolver)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("forbidden")
	}

	return nil
}

func (s *service) ListMembers(ctx context.Context, projectID uint) ([]ProjectMember, error) {
	return nil, nil
}

func (s *service) InviteMember(ctx context.Context, projectID uint, userID uint, role string, invitedBy uint) error {

	// check existing member
	existing, err := s.repo.GetMemberByUser(ctx, projectID, userID)
	if err != nil {
		return err
	}
	if existing != nil {
		return errors.New("user is already a project member")
	}

	// build invitation ONCE
	invite := &ProjectInvitation{
		ProjectID: projectID,
		Email:     "", // resolved from userID (should come from repo or user service)
		InvitedBy: invitedBy,
		Role:      role,
		Status:    "pending",
		Token:     uuid.NewString(),
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}

	// repo only persists
	return s.repo.CreateInvitation(ctx, invite)
}

func (s *service) AcceptProjectInvitation(ctx context.Context, req *AcceptProjectInvitationRequest) error {

	return nil
}

func (s *service) UpdateMember(ctx context.Context, projectID, userID uint, payload *ProjectMember) (*ProjectMember, error) {
	return nil, nil
}

func (s *service) RemoveMember(ctx context.Context, projectID, userID uint) error { return nil }

func (s *service) ListEnvironments(ctx context.Context, projectID uint) ([]ProjectEnvironment, error) {
	return nil, nil
}

func (s *service) CreateEnvironment(ctx context.Context, projectID uint, payload *ProjectEnvironment) (*ProjectEnvironment, error) {
	return nil, nil
}

func (s *service) UpdateEnvironment(ctx context.Context, projectID, envID uint, payload *ProjectEnvironment) (*ProjectEnvironment, error) {
	return nil, nil
}

func (s *service) DeleteEnvironment(ctx context.Context, projectID, envID uint) error { return nil }

func (s *service) ListVariables(ctx context.Context, projectID uint) ([]ProjectVariable, error) {
	return nil, nil
}

func (s *service) CreateVariable(ctx context.Context, projectID uint, payload *ProjectVariable) (*ProjectVariable, error) {
	return nil, nil
}

func (s *service) UpdateVariable(ctx context.Context, projectID, varID uint, payload *ProjectVariable) (*ProjectVariable, error) {
	return nil, nil
}

func (s *service) DeleteVariable(ctx context.Context, projectID, varID uint) error { return nil }

func (s *service) ListFunctions(ctx context.Context, projectID uint) ([]ProjectFunction, error) {
	return nil, nil
}

func (s *service) CreateFunction(ctx context.Context, projectID uint, payload *ProjectFunction) (*ProjectFunction, error) {
	return nil, nil
}

func (s *service) UpdateFunction(ctx context.Context, projectID, fnID uint, payload *ProjectFunction) (*ProjectFunction, error) {
	return nil, nil
}

func (s *service) DeleteFunction(ctx context.Context, projectID, fnID uint) error { return nil }
