import type { ApiEnvelope, ApiListEnvelope } from '$lib/api/api-response.interface';
import * as testCasesApi from '$lib/api/test-cases';
import type {
	CreateCaseCommentRequest,
	CreateCaseRequest,
	TestCaseCommentResponse,
	TestCaseResponse,
	UpdateCaseRequest
} from '$lib/api/types';
import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
import { appendToList, removeFromList } from './cache-updates';
import { noRefetchQueryOptions } from './query-defaults';

export function useTestCases(projectId: string | undefined, suiteId: string | undefined) {
	return createQuery(() => ({
		queryKey: ['projects', projectId, 'suites', suiteId, 'cases'],
		queryFn: () => testCasesApi.listCases(projectId as string, suiteId as string),
		enabled: !!projectId && !!suiteId,
		...noRefetchQueryOptions
	}));
}

export function useTestCase(
	projectId: string | undefined,
	suiteId: string | undefined,
	caseId: string | undefined
) {
	return createQuery(() => ({
		queryKey: ['projects', projectId, 'suites', suiteId, 'cases', caseId],
		queryFn: () => testCasesApi.getCase(projectId as string, suiteId as string, caseId as string),
		enabled: !!projectId && !!suiteId && !!caseId,
		staleTime: 5 * 60 * 1000,
		gcTime: 10 * 60 * 1000,
		...noRefetchQueryOptions
	}));
}

export function useCreateTestCase(projectId: string, suiteId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: CreateCaseRequest) =>
			testCasesApi.createCase(projectId, suiteId, body),
		onSuccess: (envelope: ApiEnvelope<TestCaseResponse>) => {
			queryClient.setQueryData<ApiListEnvelope<TestCaseResponse> | undefined>(
				['projects', projectId, 'suites', suiteId, 'cases'],
				(old) => appendToList(old, envelope.data)
			);
			queryClient.setQueryData(
				['projects', projectId, 'suites', suiteId, 'cases', String(envelope.data.id)],
				envelope
			);
		}
	}));
}

export function useUpdateTestCase(projectId: string, suiteId: string, caseId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: UpdateCaseRequest) =>
			testCasesApi.updateCase(projectId, suiteId, caseId, body),
		onSuccess: (envelope: ApiEnvelope<TestCaseResponse>) => {
			queryClient.setQueryData(
				['projects', projectId, 'suites', suiteId, 'cases', caseId],
				envelope
			);
			queryClient.setQueryData<ApiListEnvelope<TestCaseResponse> | undefined>(
				['projects', projectId, 'suites', suiteId, 'cases'],
				(old) => appendToList(old, envelope.data)
			);
		}
	}));
}

export function useDeleteTestCase(projectId: string, suiteId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (caseId: string) => testCasesApi.deleteCase(projectId, suiteId, caseId),
		onSuccess: (_, caseId) => {
			const id = Number(caseId);
			queryClient.setQueryData<ApiListEnvelope<TestCaseResponse> | undefined>(
				['projects', projectId, 'suites', suiteId, 'cases'],
				(old) => removeFromList(old, id)
			);
			queryClient.removeQueries({
				queryKey: ['projects', projectId, 'suites', suiteId, 'cases', caseId]
			});
		}
	}));
}

export function useTestCaseComments(
	projectId: string | undefined,
	suiteId: string | undefined,
	caseId: string | undefined
) {
	return createQuery(() => ({
		queryKey: ['projects', projectId, 'suites', suiteId, 'cases', caseId, 'comments'],
		queryFn: () =>
			testCasesApi.listCaseComments(projectId as string, suiteId as string, caseId as string),
		enabled: !!projectId && !!suiteId && !!caseId,
		...noRefetchQueryOptions
	}));
}

export function useCreateTestCaseComment(projectId: string, suiteId: string, caseId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: CreateCaseCommentRequest) =>
			testCasesApi.createCaseComment(projectId, suiteId, caseId, body),
		onSuccess: (envelope: ApiEnvelope<TestCaseCommentResponse>) => {
			queryClient.setQueryData<ApiListEnvelope<TestCaseCommentResponse> | undefined>(
				['projects', projectId, 'suites', suiteId, 'cases', caseId, 'comments'],
				(old) => appendToList(old, envelope.data)
			);
		}
	}));
}

export function useDeleteTestCaseComment(projectId: string, suiteId: string, caseId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (commentId: string) =>
			testCasesApi.deleteCaseComment(projectId, suiteId, caseId, commentId),
		onSuccess: (_, commentId) => {
			const id = Number(commentId);
			queryClient.setQueryData<ApiListEnvelope<TestCaseCommentResponse> | undefined>(
				['projects', projectId, 'suites', suiteId, 'cases', caseId, 'comments'],
				(old) => removeFromList(old, id)
			);
		}
	}));
}
