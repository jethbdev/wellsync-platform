import axiosInstance from '../axios';
import type { ApiEnvelope, ApiListEnvelope } from './api-response.interface';
import { ensureData } from './client-helpers';
import type {
	CreateCaseRunRequest,
	CreateSuiteRunRequest,
	TestCaseRunRecordingResponse,
	TestCaseRunResponse,
	TestSuiteRunResponse
} from './types';

export async function createSuiteRun(
	projectId: string,
	suiteId: string,
	body: CreateSuiteRunRequest
): Promise<ApiEnvelope<TestSuiteRunResponse>> {
	const response = await axiosInstance.post<ApiEnvelope<TestSuiteRunResponse>>(
		`/projects/${projectId}/suites/${suiteId}/runs`,
		body
	);
	return ensureData(response.data, 'Failed to create suite run');
}

export async function listSuiteRuns(
	projectId: string,
	suiteId: string
): Promise<ApiListEnvelope<TestSuiteRunResponse>> {
	const response = await axiosInstance.get<ApiListEnvelope<TestSuiteRunResponse>>(
		`/projects/${projectId}/suites/${suiteId}/runs`
	);
	return ensureData(response.data, 'Failed to fetch suite runs');
}

export async function getSuiteRun(
	projectId: string,
	suiteId: string,
	runId: string
): Promise<ApiEnvelope<TestSuiteRunResponse>> {
	const response = await axiosInstance.get<ApiEnvelope<TestSuiteRunResponse>>(
		`/projects/${projectId}/suites/${suiteId}/runs/${runId}`
	);
	return ensureData(response.data, 'Failed to fetch suite run');
}

export async function deleteSuiteRun(
	projectId: string,
	suiteId: string,
	runId: string
): Promise<void> {
	await axiosInstance.delete(`/projects/${projectId}/suites/${suiteId}/runs/${runId}`);
}

export async function createCaseRun(
	projectId: string,
	suiteId: string,
	caseId: string,
	body: CreateCaseRunRequest
): Promise<ApiEnvelope<TestCaseRunResponse>> {
	const response = await axiosInstance.post<ApiEnvelope<TestCaseRunResponse>>(
		`/projects/${projectId}/suites/${suiteId}/cases/${caseId}/runs`,
		body
	);
	return ensureData(response.data, 'Failed to create case run');
}

export async function getCaseRun(
	projectId: string,
	suiteId: string,
	caseId: string,
	caseRunId: string
): Promise<ApiEnvelope<TestCaseRunResponse>> {
	const response = await axiosInstance.get<ApiEnvelope<TestCaseRunResponse>>(
		`/projects/${projectId}/suites/${suiteId}/cases/${caseId}/runs/${caseRunId}`
	);
	return ensureData(response.data, 'Failed to fetch case run');
}

export async function getCaseRunRecording(
	projectId: string,
	suiteId: string,
	caseId: string,
	caseRunId: string
): Promise<ApiEnvelope<TestCaseRunRecordingResponse>> {
	const response = await axiosInstance.get<ApiEnvelope<TestCaseRunRecordingResponse>>(
		`/projects/${projectId}/suites/${suiteId}/cases/${caseId}/runs/${caseRunId}/recording`
	);
	return ensureData(response.data, 'Failed to fetch case run recording');
}
