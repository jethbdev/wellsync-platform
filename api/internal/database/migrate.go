package database

import (
	"github.com/jethbdev/speck-api/internal/conversation"
	"github.com/jethbdev/speck-api/internal/notification"
	"github.com/jethbdev/speck-api/internal/project"
	"github.com/jethbdev/speck-api/internal/testcase"
	"github.com/jethbdev/speck-api/internal/testrun"
	"github.com/jethbdev/speck-api/internal/testsuite"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&conversation.Conversation{},
		&conversation.Message{},
		&conversation.MessageMention{},
		&conversation.ToolCall{},
		&notification.Notification{},
		&project.Project{},
		&project.ProjectMember{},
		&project.ProjectEnvironment{},
		&project.ProjectVariable{},
		&project.ProjectFunction{},
		&testcase.TestCase{},
		&testcase.TestCaseComment{},
		&testsuite.TestSuite{},
		&testsuite.TestSuiteFunction{},
		&testsuite.TestSuiteVariable{},
		&testrun.TestSuiteRun{},
		&testrun.TestCaseRun{},
		&testrun.TestCaseRunRecording{},
		&testrun.TestStepResult{},
	)
}
