package testcase

type CreateCaseRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Order       int    `json:"order"`
	Code        string `json:"code"`
}

type UpdateCaseRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Order       int    `json:"order"`
	Code        string `json:"code"`
}

type CreateCommentRequest struct {
	Content string `json:"content"`
}

type TestCaseResponse struct {
	ID          uint   `json:"id"`
	TestSuiteID uint   `json:"test_suite_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Order       int    `json:"order"`
	Code        string `json:"code"`
}

type TestCaseCommentResponse struct {
	ID         uint   `json:"id"`
	TestCaseID uint   `json:"test_case_id"`
	UserID     uint   `json:"user_id"`
	Content    string `json:"content"`
}

type ListMeta struct {
	Total int `json:"total"`
}

type TestCaseEnvelope struct {
	Data TestCaseResponse `json:"data"`
}

type TestCaseListEnvelope struct {
	Data []TestCaseResponse `json:"data"`
	Meta ListMeta           `json:"meta"`
}

type TestCaseCommentEnvelope struct {
	Data TestCaseCommentResponse `json:"data"`
}

type TestCaseCommentListEnvelope struct {
	Data []TestCaseCommentResponse `json:"data"`
	Meta ListMeta                  `json:"meta"`
}

type ErrorResponse struct {
	Message string `json:"message"`
}
