import type { ApiEnvelope, ApiListEnvelope } from '$lib/api/api-response.interface';
import type { ListNotificationsParams } from '$lib/api/notifications';
import * as notificationsApi from '$lib/api/notifications';
import type { NotificationResponse } from '$lib/api/types';
import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
import { removeFromList } from './cache-updates';
import { noRefetchQueryOptions } from './query-defaults';

export function useNotifications(params?: ListNotificationsParams) {
	return createQuery(() => ({
		queryKey: ['notifications', params?.read ?? null, params?.limit ?? null],
		queryFn: () => notificationsApi.listNotifications(params),
		...noRefetchQueryOptions
	}));
}

export function useMarkNotificationRead() {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (notificationId: string) =>
			notificationsApi.markNotificationAsRead(notificationId),
		onSuccess: (envelope: ApiEnvelope<NotificationResponse>) => {
			const updated = envelope.data;
			queryClient.setQueriesData<ApiListEnvelope<NotificationResponse>>(
				{ queryKey: ['notifications'] },
				(old) => {
					if (!old) return old;
					return {
						...old,
						data: old.data.map((n) => (n.id === updated.id ? { ...n, ...updated } : n))
					};
				}
			);
		}
	}));
}

export function useMarkAllNotificationsRead() {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: () => notificationsApi.markAllNotificationsRead(),
		onSuccess: () => {
			queryClient.setQueriesData<ApiListEnvelope<NotificationResponse>>(
				{ queryKey: ['notifications'] },
				(old) => {
					if (!old) return old;
					return {
						...old,
						data: old.data.map((n) => ({ ...n, is_read: true }))
					};
				}
			);
		}
	}));
}

export function useDeleteNotification() {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (notificationId: string) =>
			notificationsApi.deleteNotification(notificationId),
		onSuccess: (_, notificationId) => {
			const id = Number(notificationId);
			queryClient.setQueriesData<ApiListEnvelope<NotificationResponse>>(
				{ queryKey: ['notifications'] },
				(old) => removeFromList(old, id)
			);
		}
	}));
}
