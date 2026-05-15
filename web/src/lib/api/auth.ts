import axiosInstance from '../axios';
import type { ApiEnvelope } from './api-response.interface';
import { ensureData } from './client-helpers';
import type { LoginRequest, LoginResponse, RegisterRequest, UserResponse } from './types';

export async function register(
	body: RegisterRequest
): Promise<ApiEnvelope<UserResponse>> {
	const response = await axiosInstance.post<ApiEnvelope<UserResponse>>('/auth/register', body);
	return ensureData(response.data, 'Failed to register');
}

export async function login(body: LoginRequest): Promise<ApiEnvelope<LoginResponse>> {
	const response = await axiosInstance.post<ApiEnvelope<LoginResponse>>('/auth/login', body);
	return ensureData(response.data, 'Failed to log in');
}
