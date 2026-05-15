package testrun

type CreateSuiteRunRequest struct {
	EnvironmentID *uint  `json:"environment_id"`
	Browser       string `json:"browser"`
	Headless      *bool  `json:"headless"`
	Viewport      string `json:"viewport"`
}

type CreateCaseRunRequest struct {
	EnvironmentID *uint  `json:"environment_id"`
	RecordVideo   bool   `json:"record_video"`
	Browser       string `json:"browser"`
	Headless      *bool  `json:"headless"`
	Viewport      string `json:"viewport"`
}

type TestSuiteRunResponse struct {
	ID            uint   `json:"id"`
	TestSuiteID   uint   `json:"test_suite_id"`
	EnvironmentID *uint  `json:"environment_id"`
	TriggeredBy   uint   `json:"triggered_by"`
	Status        string `json:"status"`
}

type TestCaseRunResponse struct {
	ID             uint   `json:"id"`
	TestCaseID     uint   `json:"test_case_id"`
	TestSuiteRunID *uint  `json:"test_suite_run_id"`
	EnvironmentID  *uint  `json:"environment_id"`
	TriggeredBy    uint   `json:"triggered_by"`
	Status         string `json:"status"`
}

type TestCaseRunRecordingResponse struct {
	ID            uint   `json:"id"`
	TestCaseRunID uint   `json:"test_case_run_id"`
	Status        string `json:"status"`
	URL           string `json:"url"`
}

type ListMeta struct {
	Total int `json:"total"`
}

type TestSuiteRunEnvelope struct {
	Data TestSuiteRunResponse `json:"data"`
}

type TestSuiteRunListEnvelope struct {
	Data []TestSuiteRunResponse `json:"data"`
	Meta ListMeta               `json:"meta"`
}

type TestCaseRunEnvelope struct {
	Data TestCaseRunResponse `json:"data"`
}

type TestCaseRunRecordingEnvelope struct {
	Data TestCaseRunRecordingResponse `json:"data"`
}

type ErrorResponse struct {
	Message string `json:"message"`
}
