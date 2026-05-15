package testsuite

import "gorm.io/gorm"

type TestSuite struct {
	gorm.Model
	ProjectID   uint   `gorm:"index"`
	Name        string `gorm:"index"`
	Description string `gorm:"type:text"` // plain-English intent; used as AI prompt context
	CreatedBy   uint
}

// TestSuiteVariable is a suite-scoped variable available to all test cases in the suite.
type TestSuiteVariable struct {
	gorm.Model
	TestSuiteID uint   `gorm:"uniqueIndex:idx_suite_var_name"`
	Name        string `gorm:"uniqueIndex:idx_suite_var_name"`
	Value       string
	Type        string // "String" | "Number" | "Boolean"
	CreatedBy   uint
}

// TestSuiteFunction is a suite-scoped reusable DSL function.
type TestSuiteFunction struct {
	gorm.Model
	TestSuiteID uint   `gorm:"uniqueIndex:idx_suite_func_name"`
	Name        string `gorm:"uniqueIndex:idx_suite_func_name"`
	Parameters  string `gorm:"type:text"` // JSON array: [{name, type, default}]
	Code        string `gorm:"type:text"`
	CreatedBy   uint
}
