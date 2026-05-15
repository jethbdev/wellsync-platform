package testrun

import "time"

import "gorm.io/gorm"

// ─── TEST SUITE RUN ───────────────────────────────────────────────────────────

type TestSuiteRun struct {
	gorm.Model
	TestSuiteID   uint  `gorm:"index"`
	EnvironmentID *uint `gorm:"index"` // nil = use Project.BaseURL
	TriggeredBy   uint
	Status        TestSuiteRunStatus `gorm:"index;default:'PENDING'"`
	StartedAt     *time.Time
	CompletedAt   *time.Time
	Duration      *int // milliseconds; set on completion

	// Browser config — captured at run time so historical runs reflect exact conditions
	Browser  string `gorm:"default:'chromium'"` // "chromium" | "firefox" | "webkit"
	Headless bool   `gorm:"default:true"`
	Viewport string `gorm:"default:'1280x720'"` // "WxH"
}

// Counts returns live tallies derived from TestCaseRuns.
// Call after preloading TestCaseRuns, or use a targeted query for dashboards.
func (r *TestSuiteRun) Counts(runs []TestCaseRun) (total, passed, failed, skipped int) {
	for _, cr := range runs {
		total++
		switch cr.Status {
		case CaseRunPassed:
			passed++
		case CaseRunFailed, CaseRunError, CaseRunTimeout:
			failed++
		case CaseRunSkipped:
			skipped++
		}
	}
	return
}

// ─── TEST CASE RUN ────────────────────────────────────────────────────────────

type TestCaseRun struct {
	gorm.Model
	TestCaseID     uint              `gorm:"index"`
	TestSuiteRunID *uint             `gorm:"index"` // nil = standalone run
	EnvironmentID  *uint             `gorm:"index"` // nil = use Project.BaseURL
	TriggeredBy    uint              // relevant for standalone runs
	Status         TestCaseRunStatus `gorm:"index;default:'PENDING'"`
	StartedAt      *time.Time
	CompletedAt    *time.Time
	Duration       *int   // milliseconds
	RecordVideo    bool   `gorm:"default:false"`
	Code           string `gorm:"type:text"` // DSL snapshot at run time
	ErrorMessage   string `gorm:"type:text"` // top-level error before any steps ran (e.g. parse error, browser launch failure)

	// Browser config — inherited from TestSuiteRun or set directly for standalone runs
	Browser  string `gorm:"default:'chromium'"` // "chromium" | "firefox" | "webkit"
	Headless bool   `gorm:"default:true"`
	Viewport string `gorm:"default:'1280x720'"` // "WxH"
}

// ─── TEST CASE RUN RECORDING ──────────────────────────────────────────────────

type TestCaseRunRecording struct {
	gorm.Model
	TestCaseRunID uint        `gorm:"uniqueIndex"` // one recording per run
	Status        VideoStatus `gorm:"index;default:'PENDING'"`
	StorageKey    string      // raw storage path / S3 key
	URL           string      `gorm:"type:text"` // public/signed URL; populated after upload
	FileSizeBytes *int64
	DurationMs    *int
	MimeType      string `gorm:"default:'video/webm'"`
	FailureReason string `gorm:"type:text"`
}

// ─── TEST STEP RESULT ─────────────────────────────────────────────────────────

type TestStepResult struct {
	gorm.Model
	TestCaseRunID uint  `gorm:"index"`
	ParentStepID  *uint `gorm:"index"` // nil = top-level step
	StepNumber    int
	StepName      string
	StmtType      string         // e.g. ClickStmt, IfStmt, RepeatStmt
	ContextType   string         // e.g. CONDITIONAL, LOOP, FUNCTION
	Status        TestStepStatus `gorm:"index;default:'PENDING'"`
	StartedAt     *time.Time
	CompletedAt   *time.Time
	Duration      *int   // milliseconds
	ErrorMessage  string `gorm:"type:text"`
	ScreenshotURL string `gorm:"type:text"` // storage path / URL; empty if no screenshot
	Logs          string `gorm:"type:text"`
	RetryCount    int    `gorm:"default:0"`
	IsLastStep    bool   `gorm:"default:false"`
}

// ─── ENUMS ────────────────────────────────────────────────────────────────────

type TestSuiteRunStatus string

const (
	SuiteRunPending   TestSuiteRunStatus = "PENDING"
	SuiteRunRunning   TestSuiteRunStatus = "RUNNING"
	SuiteRunCompleted TestSuiteRunStatus = "COMPLETED"
	SuiteRunFailed    TestSuiteRunStatus = "FAILED"
	SuiteRunCancelled TestSuiteRunStatus = "CANCELLED"
	SuiteRunTimeout   TestSuiteRunStatus = "TIMEOUT"
)

type TestCaseRunStatus string

const (
	CaseRunPending TestCaseRunStatus = "PENDING"
	CaseRunRunning TestCaseRunStatus = "RUNNING"
	CaseRunPassed  TestCaseRunStatus = "PASSED"
	CaseRunFailed  TestCaseRunStatus = "FAILED"
	CaseRunSkipped TestCaseRunStatus = "SKIPPED"
	CaseRunTimeout TestCaseRunStatus = "TIMEOUT"
	CaseRunError   TestCaseRunStatus = "ERROR"
)

type TestStepStatus string

const (
	StepPending TestStepStatus = "PENDING"
	StepRunning TestStepStatus = "RUNNING"
	StepPassed  TestStepStatus = "PASSED"
	StepFailed  TestStepStatus = "FAILED"
	StepSkipped TestStepStatus = "SKIPPED"
	StepTimeout TestStepStatus = "TIMEOUT"
	StepError   TestStepStatus = "ERROR"
)

type VideoStatus string

const (
	VideoStatusPending     VideoStatus = "PENDING"
	VideoStatusRecording   VideoStatus = "RECORDING"
	VideoStatusProcessing  VideoStatus = "PROCESSING"
	VideoStatusReady       VideoStatus = "READY"
	VideoStatusFailed      VideoStatus = "FAILED"
	VideoStatusUnavailable VideoStatus = "UNAVAILABLE"
)
