package project

type CreateProjectRequest struct {
	Name    string `json:"name"`
	BaseURL string `json:"base_url"`
}

type UpdateProjectRequest struct {
	Name    string `json:"name"`
	BaseURL string `json:"base_url"`
}

type AddMemberRequest struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
}

type AcceptProjectInvitationRequest struct {
	Token string `json:"token"`
	UserID uint `json:"user_id"`
}

type UpdateMemberRequest struct {
	Role string `json:"role"`
}

type CreateEnvironmentRequest struct {
	Name        string `json:"name"`
	BaseURL     string `json:"base_url"`
	Description string `json:"description"`
}

type UpdateEnvironmentRequest struct {
	Name        string `json:"name"`
	BaseURL     string `json:"base_url"`
	Description string `json:"description"`
}

type CreateVariableRequest struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	Type  string `json:"type"`
}

type UpdateVariableRequest struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	Type  string `json:"type"`
}

type CreateFunctionRequest struct {
	Name       string `json:"name"`
	Parameters string `json:"parameters"`
	Code       string `json:"code"`
}

type UpdateFunctionRequest struct {
	Name       string `json:"name"`
	Parameters string `json:"parameters"`
	Code       string `json:"code"`
}

type ProjectResponse struct {
	ID      uint   `json:"id"`
	Name    string `json:"name"`
	BaseURL string `json:"base_url"`
	OwnerID uint   `json:"owner_id"`
}

type ProjectMemberResponse struct {
	ID        uint   `json:"id"`
	ProjectID uint   `json:"project_id"`
	UserID    uint   `json:"user_id"`
	Role      string `json:"role"`
}

type ProjectEnvironmentResponse struct {
	ID          uint   `json:"id"`
	ProjectID   uint   `json:"project_id"`
	Name        string `json:"name"`
	BaseURL     string `json:"base_url"`
	Description string `json:"description"`
}

type ProjectVariableResponse struct {
	ID        uint   `json:"id"`
	ProjectID uint   `json:"project_id"`
	Name      string `json:"name"`
	Value     string `json:"value"`
	Type      string `json:"type"`
}

type ProjectFunctionResponse struct {
	ID         uint   `json:"id"`
	ProjectID  uint   `json:"project_id"`
	Name       string `json:"name"`
	Parameters string `json:"parameters"`
	Code       string `json:"code"`
}

type ListMeta struct {
	Total int `json:"total"`
}

type ProjectEnvelope struct {
	Data ProjectResponse `json:"data"`
}

type ProjectListEnvelope struct {
	Data []ProjectResponse `json:"data"`
	Meta ListMeta          `json:"meta"`
}

type ProjectMemberEnvelope struct {
	Data ProjectMemberResponse `json:"data"`
}

type ProjectMemberListEnvelope struct {
	Data []ProjectMemberResponse `json:"data"`
	Meta ListMeta                `json:"meta"`
}

type ProjectEnvironmentEnvelope struct {
	Data ProjectEnvironmentResponse `json:"data"`
}

type ProjectEnvironmentListEnvelope struct {
	Data []ProjectEnvironmentResponse `json:"data"`
	Meta ListMeta                     `json:"meta"`
}

type ProjectVariableEnvelope struct {
	Data ProjectVariableResponse `json:"data"`
}

type ProjectVariableListEnvelope struct {
	Data []ProjectVariableResponse `json:"data"`
	Meta ListMeta                  `json:"meta"`
}

type ProjectFunctionEnvelope struct {
	Data ProjectFunctionResponse `json:"data"`
}

type ProjectFunctionListEnvelope struct {
	Data []ProjectFunctionResponse `json:"data"`
	Meta ListMeta                  `json:"meta"`
}

type ErrorResponse struct {
	Message string `json:"message"`
}