import axiosInstance from '../axios';
import type { ApiEnvelope, ApiListEnvelope } from './api-response.interface';
import { ensureData } from './client-helpers';
import type { MarkAllAsReadResponse, NotificationResponse } from './types';

export type ListNotificationsParams = {
	read?: boolean;
	limit?: number;
};

export async function listNotifications(
	params?: ListNotificationsParams
): Promise<ApiListEnvelope<NotificationResponse>> {
	const response = await axiosInstance.get<ApiListEnvelope<NotificationResponse>>(
		'/notifications',
		{ params }
	);
	return ensureData(response.data, 'Failed to fetch notifications');
}

export async function markNotificationAsRead(
	notificationId: string
): Promise<ApiEnvelope<NotificationResponse>> {
	const response = await axiosInstance.patch<ApiEnvelope<NotificationResponse>>(
		`/notifications/${notificationId}/read`
	);
	return ensureData(response.data, 'Failed to mark notification as read');
}

export async function markAllNotificationsRead(): Promise<ApiEnvelope<MarkAllAsReadResponse>> {
	const response = await axiosInstance.patch<ApiEnvelope<MarkAllAsReadResponse>>(
		'/notifications/read-all'
	);
	return ensureData(response.data, 'Failed to mark all notifications read');
}

export async function deleteNotification(notificationId: string): Promise<void> {
	await axiosInstance.delete(`/notifications/${notificationId}`);
}
