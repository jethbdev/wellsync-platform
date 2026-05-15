import axiosInstance from '../axios';
import type { ApiEnvelope } from './api-response.interface';
import { ensureData } from './client-helpers';
import type { ChangePasswordRequest, UpdateMeRequest, UserResponse } from './types';

export async function getMe(): Promise<ApiEnvelope<UserResponse>> {
	const response = await axiosInstance.get<ApiEnvelope<UserResponse>>('/users/me');
	return ensureData(response.data, 'Failed to fetch current user');
}

/** PATCH returns 200 with no JSON body — refetch `/users/me` after success if needed. */
export async function updateMe(body: UpdateMeRequest): Promise<void> {
	await axiosInstance.patch('/users/me', body);
}

export async function changePassword(body: ChangePasswordRequest): Promise<void> {
	await axiosInstance.patch('/users/me/password', body);
}
