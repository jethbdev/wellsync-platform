import axiosInstance from '../axios';
import type { ApiEnvelope, ApiListEnvelope } from './api-response.interface';
import { ensureData } from './client-helpers';
import type { CreateSuiteRequest, TestSuiteResponse, UpdateSuiteRequest } from './types';

export async function listSuites(projectId: string): Promise<ApiListEnvelope<TestSuiteResponse>> {
	const response = await axiosInstance.get<ApiListEnvelope<TestSuiteResponse>>(
		`/projects/${projectId}/suites`
	);
	return ensureData(response.data, 'Failed to fetch test suites');
}

export async function createSuite(
	projectId: string,
	body: CreateSuiteRequest
): Promise<ApiEnvelope<TestSuiteResponse>> {
	const response = await axiosInstance.post<ApiEnvelope<TestSuiteResponse>>(
		`/projects/${projectId}/suites`,
		body
	);
	return ensureData(response.data, 'Failed to create test suite');
}

export async function getSuite(
	projectId: string,
	suiteId: string
): Promise<ApiEnvelope<TestSuiteResponse>> {
	const response = await axiosInstance.get<ApiEnvelope<TestSuiteResponse>>(
		`/projects/${projectId}/suites/${suiteId}`
	);
	return ensureData(response.data, 'Failed to fetch test suite');
}

export async function updateSuite(
	projectId: string,
	suiteId: string,
	body: UpdateSuiteRequest
): Promise<ApiEnvelope<TestSuiteResponse>> {
	const response = await axiosInstance.patch<ApiEnvelope<TestSuiteResponse>>(
		`/projects/${projectId}/suites/${suiteId}`,
		body
	);
	return ensureData(response.data, 'Failed to update test suite');
}

export async function deleteSuite(projectId: string, suiteId: string): Promise<void> {
	await axiosInstance.delete(`/projects/${projectId}/suites/${suiteId}`);
}
