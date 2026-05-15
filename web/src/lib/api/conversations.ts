import axiosInstance from '../axios';
import type { ApiEnvelope, ApiListEnvelope } from './api-response.interface';
import { ensureData } from './client-helpers';
import type {
	ConversationResponse,
	CreateConversationRequest,
	CreateMessageRequest,
	CreateProjectChatMessageRequest,
	ListProjectChatMessagesParams,
	MessageResponse,
	ToolCallResponse,
	UpdateConversationRequest
} from './types';

export async function listConversations(
	projectId: string
): Promise<ApiListEnvelope<ConversationResponse>> {
	const response = await axiosInstance.get<ApiListEnvelope<ConversationResponse>>(
		`/projects/${projectId}/conversations`
	);
	return ensureData(response.data, 'Failed to fetch conversations');
}

export async function createConversation(
	projectId: string,
	body: CreateConversationRequest
): Promise<ApiEnvelope<ConversationResponse>> {
	const response = await axiosInstance.post<ApiEnvelope<ConversationResponse>>(
		`/projects/${projectId}/conversations`,
		body
	);
	return ensureData(response.data, 'Failed to create conversation');
}

export async function getConversation(
	projectId: string,
	conversationId: string
): Promise<ApiEnvelope<ConversationResponse>> {
	const response = await axiosInstance.get<ApiEnvelope<ConversationResponse>>(
		`/projects/${projectId}/conversations/${conversationId}`
	);
	return ensureData(response.data, 'Failed to fetch conversation');
}

export async function updateConversation(
	projectId: string,
	conversationId: string,
	body: UpdateConversationRequest
): Promise<ApiEnvelope<ConversationResponse>> {
	const response = await axiosInstance.patch<ApiEnvelope<ConversationResponse>>(
		`/projects/${projectId}/conversations/${conversationId}`,
		body
	);
	return ensureData(response.data, 'Failed to update conversation');
}

export async function deleteConversation(
	projectId: string,
	conversationId: string
): Promise<void> {
	await axiosInstance.delete(`/projects/${projectId}/conversations/${conversationId}`);
}

export async function createMessage(
	projectId: string,
	conversationId: string,
	body: CreateMessageRequest
): Promise<ApiEnvelope<MessageResponse>> {
	const response = await axiosInstance.post<ApiEnvelope<MessageResponse>>(
		`/projects/${projectId}/conversations/${conversationId}/messages`,
		body
	);
	return ensureData(response.data, 'Failed to create message');
}

export async function listMessages(
	projectId: string,
	conversationId: string
): Promise<ApiListEnvelope<MessageResponse>> {
	const response = await axiosInstance.get<ApiListEnvelope<MessageResponse>>(
		`/projects/${projectId}/conversations/${conversationId}/messages`
	);
	return ensureData(response.data, 'Failed to fetch messages');
}

export async function listToolCalls(
	projectId: string,
	conversationId: string
): Promise<ApiListEnvelope<ToolCallResponse>> {
	const response = await axiosInstance.get<ApiListEnvelope<ToolCallResponse>>(
		`/projects/${projectId}/conversations/${conversationId}/tool-calls`
	);
	return ensureData(response.data, 'Failed to fetch tool calls');
}

/** Single CHAT-type conversation for the project (auto-created on first access). */
export async function getProjectChat(
	projectId: string
): Promise<ApiEnvelope<ConversationResponse>> {
	const response = await axiosInstance.get<ApiEnvelope<ConversationResponse>>(
		`/projects/${projectId}/chat`
	);
	return ensureData(response.data, 'Failed to fetch project chat');
}

export async function createProjectChatMessage(
	projectId: string,
	body: CreateProjectChatMessageRequest
): Promise<ApiEnvelope<MessageResponse>> {
	const response = await axiosInstance.post<ApiEnvelope<MessageResponse>>(
		`/projects/${projectId}/chat/messages`,
		body
	);
	return ensureData(response.data, 'Failed to send project chat message');
}

/** Flat array response (not wrapped in `{ data, meta }`). */
export async function listProjectChatMessages(
	projectId: string,
	params?: ListProjectChatMessagesParams
): Promise<MessageResponse[]> {
	const response = await axiosInstance.get<MessageResponse[]>(
		`/projects/${projectId}/chat/messages`,
		{ params }
	);
	return response.data;
}
