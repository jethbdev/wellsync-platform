package project

import (
	"time"

	"github.com/jethbdev/speck-api/internal/user"
	"gorm.io/gorm"
)

type Project struct {
	gorm.Model
	Name    string
	BaseURL string
	OwnerID uint
	Owner   *user.User `gorm:"foreignKey:OwnerID"`

	Members      []ProjectMember      `gorm:"foreignKey:ProjectID"`
	Environments []ProjectEnvironment `gorm:"foreignKey:ProjectID"`
	Variables    []ProjectVariable    `gorm:"foreignKey:ProjectID"`
	Functions    []ProjectFunction    `gorm:"foreignKey:ProjectID"`
}

type ProjectMember struct {
	gorm.Model

	ProjectID uint `gorm:"uniqueIndex:uniq_project_user"`
	UserID    uint `gorm:"uniqueIndex:uniq_project_user"`

	User *user.User `gorm:"foreignKey:UserID"`

	Role string `gorm:"type:varchar(50)"`

	InvitedBy uint
	JoinedAt  time.Time
}

type ProjectInvitation struct {
	gorm.Model

	ProjectID uint     `gorm:"index"`
	Project   *Project `gorm:"foreignKey:ProjectID"`

	Email string `gorm:"index"`

	InvitedBy uint
	Inviter   *user.User `gorm:"foreignKey:InvitedBy"`

	Role string `gorm:"type:varchar(50)"`

	Status InvitationStatus `gorm:"type:varchar(20);default:pending"`

	Token string `gorm:"uniqueIndex"`

	ExpiresAt time.Time `gorm:"index"`
}

// ProjectEnvironment is a named run target (e.g. staging, production, local).
// BaseURL overrides Project.BaseURL when set.
type ProjectEnvironment struct {
	gorm.Model
	ProjectID   uint   `gorm:"uniqueIndex:idx_project_env_name"`
	Name        string `gorm:"uniqueIndex:idx_project_env_name"`
	BaseURL     string
	Description string
	CreatedBy   uint
	CreatedAt   time.Time
}

type ProjectVariable struct {
	gorm.Model
	ProjectID uint   `gorm:"uniqueIndex:idx_project_var_name"`
	Name      string `gorm:"uniqueIndex:idx_project_var_name"`
	Value     string
	Type      string // "String" | "Number" | "Boolean"
	CreatedBy uint
}

type ProjectFunction struct {
	gorm.Model
	ProjectID  uint   `gorm:"uniqueIndex:idx_project_func_name"`
	Name       string `gorm:"uniqueIndex:idx_project_func_name"`
	Parameters string `gorm:"type:text"` // JSON array: [{name, type, default}]
	Code       string `gorm:"type:text"`
	CreatedBy  uint
}

type InvitationStatus string

const (
	InvitationPending  InvitationStatus = "pending"
	InvitationAccepted InvitationStatus = "accepted"
	InvitationDeclined InvitationStatus = "declined"
	InvitationExpired  InvitationStatus = "expired"
)
