package notification

import "gorm.io/gorm"

type Notification struct {
	gorm.Model
	UserID    uint
	Type      NotificationType
	Title     string
	Message   string `gorm:"type:text"`
	IsRead    bool   `gorm:"default:false"`
	ActionURL string
}

// ─── ENUMS ────────────────────────────────────────────────────────────────────

type NotificationType string

const (
	NotifProjectInvitation  NotificationType = "PROJECT_INVITATION"
	NotifMemberJoined       NotificationType = "PROJECT_MEMBER_JOINED"
	NotifRoleChanged        NotificationType = "ROLE_CHANGED"
	NotifTestSuiteCompleted NotificationType = "TEST_SUITE_COMPLETED"
	NotifFeatureUpdate      NotificationType = "FEATURE_UPDATE"
	NotifAIActionCompleted  NotificationType = "AI_ACTION_COMPLETED" // agent finished a multi-step tool action
)
