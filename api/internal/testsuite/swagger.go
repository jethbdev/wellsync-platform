package testsuite

type CreateSuiteRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type UpdateSuiteRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type TestSuiteResponse struct {
	ID          uint   `json:"id"`
	ProjectID   uint   `json:"project_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type ListMeta struct {
	Total int `json:"total"`
}

type TestSuiteEnvelope struct {
	Data TestSuiteResponse `json:"data"`
}

type TestSuiteListEnvelope struct {
	Data []TestSuiteResponse `json:"data"`
	Meta ListMeta            `json:"meta"`
}

type ErrorResponse struct {
	Message string `json:"message"`
}
