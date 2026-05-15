package testcase

import "gorm.io/gorm"

type TestCase struct {
	gorm.Model
	TestSuiteID uint   `gorm:"index"`
	Name        string `gorm:"index"`
	Description string `gorm:"type:text"` // plain-English intent; used as AI prompt context
	Order       int    `gorm:"default:0"` // execution order within the suite
	Code        string `gorm:"type:text"` // current/latest DSL; snapshotted into TestCaseRun at run time
	CreatedBy   uint
}

type TestCaseComment struct {
	gorm.Model
	TestCaseID uint   `gorm:"index"`
	UserID     uint   `gorm:"index"`
	Content    string `gorm:"type:text"`
}
