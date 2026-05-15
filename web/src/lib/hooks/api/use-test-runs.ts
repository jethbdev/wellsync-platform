import type { ApiEnvelope, ApiListEnvelope } from '$lib/api/api-response.interface';
import * as testRunsApi from '$lib/api/test-runs';
import type {
	CreateCaseRunRequest,
	CreateSuiteRunRequest,
	TestCaseRunResponse,
	TestSuiteRunResponse
} from '$lib/api/types';
import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
import { appendToList, removeFromList } from './cache-updates';
import { noRefetchQueryOptions } from './query-defaults';

export function useSuiteRuns(projectId: string | undefined, suiteId: string | undefined) {
	return createQuery(() => ({
		queryKey: ['projects', projectId, 'suites', suiteId, 'runs'],
		queryFn: () => testRunsApi.listSuiteRuns(projectId as string, suiteId as string),
		enabled: !!projectId && !!suiteId,
		...noRefetchQueryOptions
	}));
}

export function useSuiteRun(
	projectId: string | undefined,
	suiteId: string | undefined,
	runId: string | undefined
) {
	return createQuery(() => ({
		queryKey: ['projects', projectId, 'suites', suiteId, 'runs', runId],
		queryFn: () =>
			testRunsApi.getSuiteRun(projectId as string, suiteId as string, runId as string),
		enabled: !!projectId && !!suiteId && !!runId,
		staleTime: 5 * 60 * 1000,
		gcTime: 10 * 60 * 1000,
		...noRefetchQueryOptions
	}));
}

export function useCreateSuiteRun(projectId: string, suiteId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: CreateSuiteRunRequest) =>
			testRunsApi.createSuiteRun(projectId, suiteId, body),
		onSuccess: (envelope: ApiEnvelope<TestSuiteRunResponse>) => {
			queryClient.setQueryData<ApiListEnvelope<TestSuiteRunResponse> | undefined>(
				['projects', projectId, 'suites', suiteId, 'runs'],
				(old) => appendToList(old, envelope.data)
			);
			queryClient.setQueryData(
				['projects', projectId, 'suites', suiteId, 'runs', String(envelope.data.id)],
				envelope
			);
		}
	}));
}

export function useDeleteSuiteRun(projectId: string, suiteId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (runId: string) => testRunsApi.deleteSuiteRun(projectId, suiteId, runId),
		onSuccess: (_, runId) => {
			const id = Number(runId);
			queryClient.setQueryData<ApiListEnvelope<TestSuiteRunResponse> | undefined>(
				['projects', projectId, 'suites', suiteId, 'runs'],
				(old) => removeFromList(old, id)
			);
			queryClient.removeQueries({
				queryKey: ['projects', projectId, 'suites', suiteId, 'runs', runId]
			});
		}
	}));
}

export function useCaseRun(
	projectId: string | undefined,
	suiteId: string | undefined,
	caseId: string | undefined,
	caseRunId: string | undefined
) {
	return createQuery(() => ({
		queryKey: ['projects', projectId, 'suites', suiteId, 'cases', caseId, 'runs', caseRunId],
		queryFn: () =>
			testRunsApi.getCaseRun(
				projectId as string,
				suiteId as string,
				caseId as string,
				caseRunId as string
			),
		enabled: !!projectId && !!suiteId && !!caseId && !!caseRunId,
		staleTime: 5 * 60 * 1000,
		gcTime: 10 * 60 * 1000,
		...noRefetchQueryOptions
	}));
}

export function useCaseRunRecording(
	projectId: string | undefined,
	suiteId: string | undefined,
	caseId: string | undefined,
	caseRunId: string | undefined
) {
	return createQuery(() => ({
		queryKey: [
			'projects',
			projectId,
			'suites',
			suiteId,
			'cases',
			caseId,
			'runs',
			caseRunId,
			'recording'
		],
		queryFn: () =>
			testRunsApi.getCaseRunRecording(
				projectId as string,
				suiteId as string,
				caseId as string,
				caseRunId as string
			),
		enabled: !!projectId && !!suiteId && !!caseId && !!caseRunId,
		...noRefetchQueryOptions
	}));
}

export function useCreateCaseRun(projectId: string, suiteId: string, caseId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: CreateCaseRunRequest) =>
			testRunsApi.createCaseRun(projectId, suiteId, caseId, body),
		onSuccess: (envelope: ApiEnvelope<TestCaseRunResponse>) => {
			queryClient.setQueryData(
				[
					'projects',
					projectId,
					'suites',
					suiteId,
					'cases',
					caseId,
					'runs',
					String(envelope.data.id)
				],
				envelope
			);
		}
	}));
}
