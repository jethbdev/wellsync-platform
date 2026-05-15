import * as authApi from '$lib/api/auth';
import type { LoginRequest, RegisterRequest } from '$lib/api/types';
import { createMutation, useQueryClient } from '@tanstack/svelte-query';
import type { ApiEnvelope } from '$lib/api/api-response.interface';
import type { LoginResponse, UserResponse } from '$lib/api/types';

export function useRegister() {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: RegisterRequest) => authApi.register(body),
		onSuccess: (envelope: ApiEnvelope<UserResponse>) => {
			queryClient.setQueryData<ApiEnvelope<UserResponse>>(['users', 'me'], envelope);
		}
	}));
}

export function useLogin() {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: LoginRequest) => authApi.login(body),
		onSuccess: (_envelope: ApiEnvelope<LoginResponse>) => {
			/* Cookie carries session; full profile requires GET /users/me */
			void queryClient.invalidateQueries({ queryKey: ['users', 'me'] });
		}
	}));
}
