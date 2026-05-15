import axiosInstance from '../axios';
import type { ApiEnvelope, ApiListEnvelope } from './api-response.interface';
import { ensureData } from './client-helpers';
import type {
	CreateCaseCommentRequest,
	CreateCaseRequest,
	TestCaseCommentResponse,
	TestCaseResponse,
	UpdateCaseRequest
} from './types';

export async function listCases(
	projectId: string,
	suiteId: string
): Promise<ApiListEnvelope<TestCaseResponse>> {
	const response = await axiosInstance.get<ApiListEnvelope<TestCaseResponse>>(
		`/projects/${projectId}/suites/${suiteId}/cases`
	);
	return ensureData(response.data, 'Failed to fetch test cases');
}

export async function createCase(
	projectId: string,
	suiteId: string,
	body: CreateCaseRequest
): Promise<ApiEnvelope<TestCaseResponse>> {
	const response = await axiosInstance.post<ApiEnvelope<TestCaseResponse>>(
		`/projects/${projectId}/suites/${suiteId}/cases`,
		body
	);
	return ensureData(response.data, 'Failed to create test case');
}

export async function getCase(
	projectId: string,
	suiteId: string,
	caseId: string
): Promise<ApiEnvelope<TestCaseResponse>> {
	const response = await axiosInstance.get<ApiEnvelope<TestCaseResponse>>(
		`/projects/${projectId}/suites/${suiteId}/cases/${caseId}`
	);
	return ensureData(response.data, 'Failed to fetch test case');
}

export async function updateCase(
	projectId: string,
	suiteId: string,
	caseId: string,
	body: UpdateCaseRequest
): Promise<ApiEnvelope<TestCaseResponse>> {
	const response = await axiosInstance.patch<ApiEnvelope<TestCaseResponse>>(
		`/projects/${projectId}/suites/${suiteId}/cases/${caseId}`,
		body
	);
	return ensureData(response.data, 'Failed to update test case');
}

export async function deleteCase(projectId: string, suiteId: string, caseId: string): Promise<void> {
	await axiosInstance.delete(`/projects/${projectId}/suites/${suiteId}/cases/${caseId}`);
}

export async function listCaseComments(
	projectId: string,
	suiteId: string,
	caseId: string
): Promise<ApiListEnvelope<TestCaseCommentResponse>> {
	const response = await axiosInstance.get<ApiListEnvelope<TestCaseCommentResponse>>(
		`/projects/${projectId}/suites/${suiteId}/cases/${caseId}/comments`
	);
	return ensureData(response.data, 'Failed to fetch case comments');
}

export async function createCaseComment(
	projectId: string,
	suiteId: string,
	caseId: string,
	body: CreateCaseCommentRequest
): Promise<ApiEnvelope<TestCaseCommentResponse>> {
	const response = await axiosInstance.post<ApiEnvelope<TestCaseCommentResponse>>(
		`/projects/${projectId}/suites/${suiteId}/cases/${caseId}/comments`,
		body
	);
	return ensureData(response.data, 'Failed to create case comment');
}

export async function deleteCaseComment(
	projectId: string,
	suiteId: string,
	caseId: string,
	commentId: string
): Promise<void> {
	await axiosInstance.delete(
		`/projects/${projectId}/suites/${suiteId}/cases/${caseId}/comments/${commentId}`
	);
}
