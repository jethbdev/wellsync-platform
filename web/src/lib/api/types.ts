/** `RegisterRequest` / `LoginRequest` / `LoginResponse`: mirrors `api/internal/auth/swagger.go` */

export type RegisterRequest = {
	name: string;
	email: string;
	password: string;
};

export type LoginRequest = {
	email: string;
	password: string;
};

/** Login JSON body; session JWT is set as HTTP-only cookie by the server. */
export type LoginResponse = {
	id: number;
	email: string;
};

/** `UpdateMeRequest` / `ChangePasswordRequest` / profile `UserResponse`: mirrors `api/internal/user/swagger.go` */

export type UpdateMeRequest = {
	name?: string;
};

export type ChangePasswordRequest = {
	current_password: string;
	new_password: string;
};

export type UserResponse = {
	id: number;
	name: string;
	email: string;
};

/** Mirrors `api/internal/project/swagger.go` */

export type CreateProjectRequest = {
	name: string;
	base_url: string;
};

export type UpdateProjectRequest = {
	name: string;
	base_url: string;
};

export type AddMemberRequest = {
	user_id: number;
	role: string;
};

export type UpdateMemberRequest = {
	role: string;
};

export type CreateEnvironmentRequest = {
	name: string;
	base_url: string;
	description: string;
};

export type UpdateEnvironmentRequest = {
	name: string;
	base_url: string;
	description: string;
};

export type CreateVariableRequest = {
	name: string;
	value: string;
	type: string;
};

export type UpdateVariableRequest = {
	name: string;
	value: string;
	type: string;
};

export type CreateFunctionRequest = {
	name: string;
	parameters: string;
	code: string;
};

export type UpdateFunctionRequest = {
	name: string;
	parameters: string;
	code: string;
};

export type ProjectResponse = {
	id: number;
	name: string;
	base_url: string;
	owner_id: number;
};

export type ProjectMemberResponse = {
	id: number;
	project_id: number;
	user_id: number;
	role: string;
};

export type ProjectEnvironmentResponse = {
	id: number;
	project_id: number;
	name: string;
	base_url: string;
	description: string;
};

export type ProjectVariableResponse = {
	id: number;
	project_id: number;
	name: string;
	value: string;
	type: string;
};

export type ProjectFunctionResponse = {
	id: number;
	project_id: number;
	name: string;
	parameters: string;
	code: string;
};

/** Mirrors `api/internal/testsuite/swagger.go` */

export type CreateSuiteRequest = {
	name: string;
	description: string;
};

export type UpdateSuiteRequest = {
	name: string;
	description: string;
};

export type TestSuiteResponse = {
	id: number;
	project_id: number;
	name: string;
	description: string;
};

/** Mirrors `api/internal/testcase/swagger.go` */

export type CreateCaseRequest = {
	name: string;
	description: string;
	order: number;
	code: string;
};

export type UpdateCaseRequest = {
	name: string;
	description: string;
	order: number;
	code: string;
};

export type CreateCaseCommentRequest = {
	content: string;
};

export type TestCaseResponse = {
	id: number;
	test_suite_id: number;
	name: string;
	description: string;
	order: number;
	code: string;
};

export type TestCaseCommentResponse = {
	id: number;
	test_case_id: number;
	user_id: number;
	content: string;
};

/** Mirrors `api/internal/testrun/swagger.go` */

export type CreateSuiteRunRequest = {
	environment_id: number | null;
	browser: string;
	headless: boolean | null;
	viewport: string;
};

export type CreateCaseRunRequest = {
	environment_id: number | null;
	record_video: boolean;
	browser: string;
	headless: boolean | null;
	viewport: string;
};

export type TestSuiteRunResponse = {
	id: number;
	test_suite_id: number;
	environment_id: number | null;
	triggered_by: number;
	status: string;
};

export type TestCaseRunResponse = {
	id: number;
	test_case_id: number;
	test_suite_run_id: number | null;
	environment_id: number | null;
	triggered_by: number;
	status: string;
};

export type TestCaseRunRecordingResponse = {
	id: number;
	test_case_run_id: number;
	status: string;
	url: string;
};

/** Mirrors `api/internal/conversation/swagger.go` */

export type ConversationType = 'AI' | 'CHAT';

export type CreateConversationRequest = {
	title?: string;
};

export type UpdateConversationRequest = {
	title?: string;
	status?: string;
};

export type CreateMessageRequest = {
	content: string;
};

export type ChatMentionInput = {
	entity_type: string;
	entity_id: number;
	display_name: string;
};

export type CreateProjectChatMessageRequest = {
	content: string;
	mentions?: ChatMentionInput[];
};

export type ListProjectChatMessagesParams = {
	limit?: number;
	before?: number;
};

export type ConversationResponse = {
	id: number;
	project_id: number;
	user_id?: number | null;
	type: ConversationType;
	title: string;
	status: string;
	last_message_at?: string | null;
};

export type MessageResponse = {
	id: number;
	conversation_id: number;
	role: string;
	content: string;
};

export type ToolCallResponse = {
	id: number;
	message_id: number;
	tool_name: string;
	status: string;
	output: string;
};

/** Mirrors `api/internal/notification/swagger.go` */

export type NotificationResponse = {
	id: number;
	user_id: number;
	type: string;
	title: string;
	message: string;
	is_read: boolean;
	action_url: string;
};

export type MarkAllAsReadResponse = {
	updated: number;
};
