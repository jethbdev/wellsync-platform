import type { ApiEnvelope, ApiListEnvelope } from '$lib/api/api-response.interface';
import * as testSuitesApi from '$lib/api/test-suites';
import type { CreateSuiteRequest, TestSuiteResponse, UpdateSuiteRequest } from '$lib/api/types';
import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
import { appendToList, removeFromList } from './cache-updates';
import { noRefetchQueryOptions } from './query-defaults';

export function useTestSuites(projectId: string | undefined) {
	return createQuery(() => ({
		queryKey: ['projects', projectId, 'suites'],
		queryFn: () => testSuitesApi.listSuites(projectId as string),
		enabled: !!projectId,
		...noRefetchQueryOptions
	}));
}

export function useTestSuite(projectId: string | undefined, suiteId: string | undefined) {
	return createQuery(() => ({
		queryKey: ['projects', projectId, 'suites', suiteId],
		queryFn: () => testSuitesApi.getSuite(projectId as string, suiteId as string),
		enabled: !!projectId && !!suiteId,
		staleTime: 5 * 60 * 1000,
		gcTime: 10 * 60 * 1000,
		...noRefetchQueryOptions
	}));
}

export function useCreateTestSuite(projectId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: CreateSuiteRequest) => testSuitesApi.createSuite(projectId, body),
		onSuccess: (envelope: ApiEnvelope<TestSuiteResponse>) => {
			queryClient.setQueryData<ApiListEnvelope<TestSuiteResponse> | undefined>(
				['projects', projectId, 'suites'],
				(old) => appendToList(old, envelope.data)
			);
			queryClient.setQueryData(
				['projects', projectId, 'suites', String(envelope.data.id)],
				envelope
			);
		}
	}));
}

export function useUpdateTestSuite(projectId: string, suiteId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: UpdateSuiteRequest) =>
			testSuitesApi.updateSuite(projectId, suiteId, body),
		onSuccess: (envelope: ApiEnvelope<TestSuiteResponse>) => {
			queryClient.setQueryData(['projects', projectId, 'suites', suiteId], envelope);
			queryClient.setQueryData<ApiListEnvelope<TestSuiteResponse> | undefined>(
				['projects', projectId, 'suites'],
				(old) => appendToList(old, envelope.data)
			);
		}
	}));
}

export function useDeleteTestSuite(projectId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (suiteId: string) => testSuitesApi.deleteSuite(projectId, suiteId),
		onSuccess: (_, suiteId) => {
			const id = Number(suiteId);
			queryClient.setQueryData<ApiListEnvelope<TestSuiteResponse> | undefined>(
				['projects', projectId, 'suites'],
				(old) => removeFromList(old, id)
			);
			queryClient.removeQueries({ queryKey: ['projects', projectId, 'suites', suiteId] });
		}
	}));
}
