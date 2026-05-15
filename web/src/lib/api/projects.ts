import axiosInstance from '../axios';
import type { ApiEnvelope, ApiListEnvelope } from './api-response.interface';
import { ensureData } from './client-helpers';
import type {
	AddMemberRequest,
	CreateEnvironmentRequest,
	CreateFunctionRequest,
	CreateProjectRequest,
	CreateVariableRequest,
	ProjectEnvironmentResponse,
	ProjectFunctionResponse,
	ProjectMemberResponse,
	ProjectResponse,
	ProjectVariableResponse,
	UpdateEnvironmentRequest,
	UpdateFunctionRequest,
	UpdateMemberRequest,
	UpdateProjectRequest,
	UpdateVariableRequest
} from './types';

export async function listProjects(): Promise<ApiListEnvelope<ProjectResponse>> {
	const response = await axiosInstance.get<ApiListEnvelope<ProjectResponse>>('/projects');
	return ensureData(response.data, 'Failed to fetch projects');
}

export async function createProject(
	body: CreateProjectRequest
): Promise<ApiEnvelope<ProjectResponse>> {
	const response = await axiosInstance.post<ApiEnvelope<ProjectResponse>>('/projects', body);
	return ensureData(response.data, 'Failed to create project');
}

export async function getProject(projectId: string): Promise<ApiEnvelope<ProjectResponse>> {
	const response = await axiosInstance.get<ApiEnvelope<ProjectResponse>>(`/projects/${projectId}`);
	return ensureData(response.data, 'Failed to fetch project');
}

export async function updateProject(
	projectId: string,
	body: UpdateProjectRequest
): Promise<ApiEnvelope<ProjectResponse>> {
	const response = await axiosInstance.patch<ApiEnvelope<ProjectResponse>>(
		`/projects/${projectId}`,
		body
	);
	return ensureData(response.data, 'Failed to update project');
}

export async function deleteProject(projectId: string): Promise<void> {
	await axiosInstance.delete(`/projects/${projectId}`);
}

export async function listMembers(
	projectId: string
): Promise<ApiListEnvelope<ProjectMemberResponse>> {
	const response = await axiosInstance.get<ApiListEnvelope<ProjectMemberResponse>>(
		`/projects/${projectId}/members`
	);
	return ensureData(response.data, 'Failed to fetch project members');
}

export async function addMember(
	projectId: string,
	body: AddMemberRequest
): Promise<ApiEnvelope<ProjectMemberResponse>> {
	const response = await axiosInstance.post<ApiEnvelope<ProjectMemberResponse>>(
		`/projects/${projectId}/members`,
		body
	);
	return ensureData(response.data, 'Failed to add project member');
}

export async function updateMember(
	projectId: string,
	userId: string,
	body: UpdateMemberRequest
): Promise<ApiEnvelope<ProjectMemberResponse>> {
	const response = await axiosInstance.patch<ApiEnvelope<ProjectMemberResponse>>(
		`/projects/${projectId}/members/${userId}`,
		body
	);
	return ensureData(response.data, 'Failed to update project member');
}

export async function removeMember(projectId: string, userId: string): Promise<void> {
	await axiosInstance.delete(`/projects/${projectId}/members/${userId}`);
}

export async function listEnvironments(
	projectId: string
): Promise<ApiListEnvelope<ProjectEnvironmentResponse>> {
	const response = await axiosInstance.get<ApiListEnvelope<ProjectEnvironmentResponse>>(
		`/projects/${projectId}/environments`
	);
	return ensureData(response.data, 'Failed to fetch environments');
}

export async function createEnvironment(
	projectId: string,
	body: CreateEnvironmentRequest
): Promise<ApiEnvelope<ProjectEnvironmentResponse>> {
	const response = await axiosInstance.post<ApiEnvelope<ProjectEnvironmentResponse>>(
		`/projects/${projectId}/environments`,
		body
	);
	return ensureData(response.data, 'Failed to create environment');
}

export async function updateEnvironment(
	projectId: string,
	envId: string,
	body: UpdateEnvironmentRequest
): Promise<ApiEnvelope<ProjectEnvironmentResponse>> {
	const response = await axiosInstance.patch<ApiEnvelope<ProjectEnvironmentResponse>>(
		`/projects/${projectId}/environments/${envId}`,
		body
	);
	return ensureData(response.data, 'Failed to update environment');
}

export async function deleteEnvironment(projectId: string, envId: string): Promise<void> {
	await axiosInstance.delete(`/projects/${projectId}/environments/${envId}`);
}

export async function listVariables(
	projectId: string
): Promise<ApiListEnvelope<ProjectVariableResponse>> {
	const response = await axiosInstance.get<ApiListEnvelope<ProjectVariableResponse>>(
		`/projects/${projectId}/variables`
	);
	return ensureData(response.data, 'Failed to fetch variables');
}

export async function createVariable(
	projectId: string,
	body: CreateVariableRequest
): Promise<ApiEnvelope<ProjectVariableResponse>> {
	const response = await axiosInstance.post<ApiEnvelope<ProjectVariableResponse>>(
		`/projects/${projectId}/variables`,
		body
	);
	return ensureData(response.data, 'Failed to create variable');
}

export async function updateVariable(
	projectId: string,
	varId: string,
	body: UpdateVariableRequest
): Promise<ApiEnvelope<ProjectVariableResponse>> {
	const response = await axiosInstance.put<ApiEnvelope<ProjectVariableResponse>>(
		`/projects/${projectId}/variables/${varId}`,
		body
	);
	return ensureData(response.data, 'Failed to update variable');
}

export async function deleteVariable(projectId: string, varId: string): Promise<void> {
	await axiosInstance.delete(`/projects/${projectId}/variables/${varId}`);
}

export async function listFunctions(
	projectId: string
): Promise<ApiListEnvelope<ProjectFunctionResponse>> {
	const response = await axiosInstance.get<ApiListEnvelope<ProjectFunctionResponse>>(
		`/projects/${projectId}/functions`
	);
	return ensureData(response.data, 'Failed to fetch functions');
}

export async function createFunction(
	projectId: string,
	body: CreateFunctionRequest
): Promise<ApiEnvelope<ProjectFunctionResponse>> {
	const response = await axiosInstance.post<ApiEnvelope<ProjectFunctionResponse>>(
		`/projects/${projectId}/functions`,
		body
	);
	return ensureData(response.data, 'Failed to create function');
}

export async function updateFunction(
	projectId: string,
	fnId: string,
	body: UpdateFunctionRequest
): Promise<ApiEnvelope<ProjectFunctionResponse>> {
	const response = await axiosInstance.put<ApiEnvelope<ProjectFunctionResponse>>(
		`/projects/${projectId}/functions/${fnId}`,
		body
	);
	return ensureData(response.data, 'Failed to update function');
}

export async function deleteFunction(projectId: string, fnId: string): Promise<void> {
	await axiosInstance.delete(`/projects/${projectId}/functions/${fnId}`);
}
