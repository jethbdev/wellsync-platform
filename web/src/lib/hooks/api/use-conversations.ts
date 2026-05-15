import type { ApiEnvelope, ApiListEnvelope } from '$lib/api/api-response.interface';
import * as conversationsApi from '$lib/api/conversations';
import type {
	ConversationResponse,
	CreateConversationRequest,
	CreateMessageRequest,
	CreateProjectChatMessageRequest,
	ListProjectChatMessagesParams,
	MessageResponse,
	UpdateConversationRequest
} from '$lib/api/types';
import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
import { appendToList, removeFromList } from './cache-updates';
import { noRefetchQueryOptions } from './query-defaults';

export function useConversations(projectId: string | undefined) {
	return createQuery(() => ({
		queryKey: ['projects', projectId, 'conversations'],
		queryFn: () => conversationsApi.listConversations(projectId as string),
		enabled: !!projectId,
		...noRefetchQueryOptions
	}));
}

export function useConversation(projectId: string | undefined, conversationId: string | undefined) {
	return createQuery(() => ({
		queryKey: ['projects', projectId, 'conversations', conversationId],
		queryFn: () =>
			conversationsApi.getConversation(projectId as string, conversationId as string),
		enabled: !!projectId && !!conversationId,
		staleTime: 5 * 60 * 1000,
		gcTime: 10 * 60 * 1000,
		...noRefetchQueryOptions
	}));
}

export function useCreateConversation(projectId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: CreateConversationRequest) =>
			conversationsApi.createConversation(projectId, body),
		onSuccess: (envelope: ApiEnvelope<ConversationResponse>) => {
			queryClient.setQueryData<ApiListEnvelope<ConversationResponse> | undefined>(
				['projects', projectId, 'conversations'],
				(old) => appendToList(old, envelope.data)
			);
			queryClient.setQueryData(
				['projects', projectId, 'conversations', String(envelope.data.id)],
				envelope
			);
		}
	}));
}

export function useUpdateConversation(projectId: string, conversationId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: UpdateConversationRequest) =>
			conversationsApi.updateConversation(projectId, conversationId, body),
		onSuccess: (envelope: ApiEnvelope<ConversationResponse>) => {
			queryClient.setQueryData(
				['projects', projectId, 'conversations', conversationId],
				envelope
			);
			queryClient.setQueryData<ApiListEnvelope<ConversationResponse> | undefined>(
				['projects', projectId, 'conversations'],
				(old) => appendToList(old, envelope.data)
			);
		}
	}));
}

export function useDeleteConversation(projectId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (conversationId: string) =>
			conversationsApi.deleteConversation(projectId, conversationId),
		onSuccess: (_, conversationId) => {
			const id = Number(conversationId);
			queryClient.setQueryData<ApiListEnvelope<ConversationResponse> | undefined>(
				['projects', projectId, 'conversations'],
				(old) => removeFromList(old, id)
			);
			queryClient.removeQueries({
				queryKey: ['projects', projectId, 'conversations', conversationId]
			});
			queryClient.removeQueries({
				queryKey: ['projects', projectId, 'conversations', conversationId, 'messages']
			});
			queryClient.removeQueries({
				queryKey: ['projects', projectId, 'conversations', conversationId, 'tool-calls']
			});
		}
	}));
}

export function useConversationMessages(
	projectId: string | undefined,
	conversationId: string | undefined
) {
	return createQuery(() => ({
		queryKey: ['projects', projectId, 'conversations', conversationId, 'messages'],
		queryFn: () =>
			conversationsApi.listMessages(projectId as string, conversationId as string),
		enabled: !!projectId && !!conversationId,
		...noRefetchQueryOptions
	}));
}

export function useCreateMessage(projectId: string, conversationId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: CreateMessageRequest) =>
			conversationsApi.createMessage(projectId, conversationId, body),
		onSuccess: (envelope: ApiEnvelope<MessageResponse>) => {
			queryClient.setQueryData<ApiListEnvelope<MessageResponse> | undefined>(
				['projects', projectId, 'conversations', conversationId, 'messages'],
				(old) => appendToList(old, envelope.data)
			);
		}
	}));
}

export function useConversationToolCalls(
	projectId: string | undefined,
	conversationId: string | undefined
) {
	return createQuery(() => ({
		queryKey: ['projects', projectId, 'conversations', conversationId, 'tool-calls'],
		queryFn: () =>
			conversationsApi.listToolCalls(projectId as string, conversationId as string),
		enabled: !!projectId && !!conversationId,
		...noRefetchQueryOptions
	}));
}

export function useProjectChat(projectId: string | undefined) {
	return createQuery(() => ({
		queryKey: ['projects', projectId, 'chat'],
		queryFn: () => conversationsApi.getProjectChat(projectId as string),
		enabled: !!projectId,
		...noRefetchQueryOptions
	}));
}

export function useProjectChatMessages(
	projectId: string | undefined,
	params?: ListProjectChatMessagesParams
) {
	return createQuery(() => ({
		queryKey: ['projects', projectId, 'chat', 'messages', params ?? {}],
		queryFn: () =>
			conversationsApi.listProjectChatMessages(projectId as string, params),
		enabled: !!projectId,
		...noRefetchQueryOptions
	}));
}

export function useCreateProjectChatMessage(projectId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: CreateProjectChatMessageRequest) =>
			conversationsApi.createProjectChatMessage(projectId, body),
		onSuccess: () => {
			queryClient.invalidateQueries({ queryKey: ['projects', projectId, 'chat'] });
			queryClient.invalidateQueries({ queryKey: ['projects', projectId, 'chat', 'messages'] });
		}
	}));
}
