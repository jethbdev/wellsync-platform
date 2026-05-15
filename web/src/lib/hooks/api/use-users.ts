import type { ApiEnvelope } from '$lib/api/api-response.interface';
import * as usersApi from '$lib/api/users';
import type { ChangePasswordRequest, UpdateMeRequest } from '$lib/api/types';
import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
import { noRefetchQueryOptions } from './query-defaults';

export function useMe() {
	return createQuery(() => ({
		queryKey: ['users', 'me'],
		queryFn: () => usersApi.getMe(),
		...noRefetchQueryOptions
	}));
}

export function useUpdateMe() {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: UpdateMeRequest) => usersApi.updateMe(body),
		onSuccess: () => {
			void queryClient.invalidateQueries({ queryKey: ['users', 'me'] });
		}
	}));
}

export function useChangePassword() {
	return createMutation(() => ({
		mutationFn: (body: ChangePasswordRequest) => usersApi.changePassword(body)
	}));
}
