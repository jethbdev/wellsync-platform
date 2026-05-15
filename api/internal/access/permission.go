package access

import (
	"context"
	"slices"
)

type Role string

const (
	RoleOwner  Role = "owner"
	RoleEditor Role = "editor"
	RoleViewer Role = "viewer"
)

type Permission string

const (
	PermProjectDelete Permission = "project:delete"
	PermBillingManage Permission = "billing:manage"
	PermMemberManage  Permission = "member:manage"
	PermSettingsEdit  Permission = "settings:edit"
	PermSuiteWrite    Permission = "suite:write"
	PermTestRun       Permission = "test:run"
	PermCaseWrite     Permission = "case:write"
	PermResultView    Permission = "result:view"
	PermReportExport  Permission = "report:export"
	PermCommentWrite  Permission = "comment:write"
)

var rolePermissions = map[Role][]Permission{
	RoleOwner: {
		PermProjectDelete, PermBillingManage, PermMemberManage,
		PermSettingsEdit, PermSuiteWrite, PermTestRun,
		PermCaseWrite, PermResultView, PermReportExport, PermCommentWrite,
	},
	RoleEditor: {
		PermSuiteWrite, PermTestRun, PermCaseWrite,
		PermResultView, PermCommentWrite,
	},
	RoleViewer: {
		PermResultView,
	},
}

func HasPermission(role Role, perm Permission) bool {
	return slices.Contains(rolePermissions[role], perm)
}

type RoleResolver interface {
	GetUserRoleInProject(ctx context.Context, userID uint, projectID uint) (Role, error)
}

func CanUser(
	ctx context.Context,
	userID uint,
	projectID uint,
	permission Permission,
	resolver RoleResolver,
) (bool, error) {
	role, err := resolver.GetUserRoleInProject(ctx, userID, projectID)
	if err != nil {
		return false, err
	}

	return HasPermission(role, permission), nil
}
