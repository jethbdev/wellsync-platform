import type { ApiEnvelope, ApiListEnvelope } from '$lib/api/api-response.interface';
import * as projectsApi from '$lib/api/projects';
import type {
	AddMemberRequest,
	CreateEnvironmentRequest,
	CreateFunctionRequest,
	CreateProjectRequest,
	CreateVariableRequest,
	ProjectEnvironmentResponse,
	ProjectFunctionResponse,
	ProjectMemberResponse,
	ProjectResponse,
	ProjectVariableResponse,
	UpdateEnvironmentRequest,
	UpdateFunctionRequest,
	UpdateMemberRequest,
	UpdateProjectRequest,
	UpdateVariableRequest
} from '$lib/api/types';
import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
import { appendToList, removeFromList } from './cache-updates';
import { noRefetchQueryOptions } from './query-defaults';

export function useProjects() {
	return createQuery(() => ({
		queryKey: ['projects'],
		queryFn: () => projectsApi.listProjects(),
		...noRefetchQueryOptions
	}));
}

export function useProject(projectId: string | undefined) {
	return createQuery(() => ({
		queryKey: ['projects', projectId],
		queryFn: () => projectsApi.getProject(projectId as string),
		enabled: !!projectId,
		staleTime: 5 * 60 * 1000,
		gcTime: 10 * 60 * 1000,
		...noRefetchQueryOptions
	}));
}

export function useCreateProject() {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: CreateProjectRequest) => projectsApi.createProject(body),
		onSuccess: (envelope: ApiEnvelope<ProjectResponse>) => {
			queryClient.setQueryData<ApiListEnvelope<ProjectResponse> | undefined>(
				['projects'],
				(old) => appendToList(old, envelope.data)
			);
			queryClient.setQueryData(['projects', String(envelope.data.id)], envelope);
		}
	}));
}

export function useUpdateProject(projectId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: UpdateProjectRequest) => projectsApi.updateProject(projectId, body),
		onSuccess: (envelope: ApiEnvelope<ProjectResponse>) => {
			queryClient.setQueryData(['projects', projectId], envelope);
			queryClient.setQueryData<ApiListEnvelope<ProjectResponse> | undefined>(
				['projects'],
				(old) => appendToList(old, envelope.data)
			);
		}
	}));
}

export function useDeleteProject() {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (projectId: string) => projectsApi.deleteProject(projectId),
		onSuccess: (_, projectId) => {
			const id = Number(projectId);
			queryClient.setQueryData<ApiListEnvelope<ProjectResponse> | undefined>(
				['projects'],
				(old) => removeFromList(old, id)
			);
			queryClient.removeQueries({ queryKey: ['projects', projectId] });
		}
	}));
}

export function useProjectMembers(projectId: string | undefined) {
	return createQuery(() => ({
		queryKey: ['projects', projectId, 'members'],
		queryFn: () => projectsApi.listMembers(projectId as string),
		enabled: !!projectId,
		...noRefetchQueryOptions
	}));
}

export function useAddMember(projectId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: AddMemberRequest) => projectsApi.addMember(projectId, body),
		onSuccess: (envelope: ApiEnvelope<ProjectMemberResponse>) => {
			queryClient.setQueryData<ApiListEnvelope<ProjectMemberResponse> | undefined>(
				['projects', projectId, 'members'],
				(old) => appendToList(old, envelope.data)
			);
		}
	}));
}

export function useUpdateMember(projectId: string, userId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: UpdateMemberRequest) =>
			projectsApi.updateMember(projectId, userId, body),
		onSuccess: (envelope: ApiEnvelope<ProjectMemberResponse>) => {
			queryClient.setQueryData<ApiListEnvelope<ProjectMemberResponse> | undefined>(
				['projects', projectId, 'members'],
				(old) => appendToList(old, envelope.data)
			);
		}
	}));
}

export function useRemoveMember(projectId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (userId: string) => projectsApi.removeMember(projectId, userId),
		onSuccess: (_, userId) => {
			const id = Number(userId);
			queryClient.setQueryData<ApiListEnvelope<ProjectMemberResponse> | undefined>(
				['projects', projectId, 'members'],
				(old) => removeFromList(old, id)
			);
		}
	}));
}

export function useProjectEnvironments(projectId: string | undefined) {
	return createQuery(() => ({
		queryKey: ['projects', projectId, 'environments'],
		queryFn: () => projectsApi.listEnvironments(projectId as string),
		enabled: !!projectId,
		...noRefetchQueryOptions
	}));
}

export function useCreateEnvironment(projectId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: CreateEnvironmentRequest) =>
			projectsApi.createEnvironment(projectId, body),
		onSuccess: (envelope: ApiEnvelope<ProjectEnvironmentResponse>) => {
			queryClient.setQueryData<ApiListEnvelope<ProjectEnvironmentResponse> | undefined>(
				['projects', projectId, 'environments'],
				(old) => appendToList(old, envelope.data)
			);
		}
	}));
}

export function useUpdateEnvironment(projectId: string, envId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: UpdateEnvironmentRequest) =>
			projectsApi.updateEnvironment(projectId, envId, body),
		onSuccess: (envelope: ApiEnvelope<ProjectEnvironmentResponse>) => {
			queryClient.setQueryData<ApiListEnvelope<ProjectEnvironmentResponse> | undefined>(
				['projects', projectId, 'environments'],
				(old) => appendToList(old, envelope.data)
			);
		}
	}));
}

export function useDeleteEnvironment(projectId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (envId: string) => projectsApi.deleteEnvironment(projectId, envId),
		onSuccess: (_, envId) => {
			const id = Number(envId);
			queryClient.setQueryData<ApiListEnvelope<ProjectEnvironmentResponse> | undefined>(
				['projects', projectId, 'environments'],
				(old) => removeFromList(old, id)
			);
		}
	}));
}

export function useProjectVariables(projectId: string | undefined) {
	return createQuery(() => ({
		queryKey: ['projects', projectId, 'variables'],
		queryFn: () => projectsApi.listVariables(projectId as string),
		enabled: !!projectId,
		...noRefetchQueryOptions
	}));
}

export function useCreateVariable(projectId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: CreateVariableRequest) =>
			projectsApi.createVariable(projectId, body),
		onSuccess: (envelope: ApiEnvelope<ProjectVariableResponse>) => {
			queryClient.setQueryData<ApiListEnvelope<ProjectVariableResponse> | undefined>(
				['projects', projectId, 'variables'],
				(old) => appendToList(old, envelope.data)
			);
		}
	}));
}

export function useUpdateVariable(projectId: string, varId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: UpdateVariableRequest) =>
			projectsApi.updateVariable(projectId, varId, body),
		onSuccess: (envelope: ApiEnvelope<ProjectVariableResponse>) => {
			queryClient.setQueryData<ApiListEnvelope<ProjectVariableResponse> | undefined>(
				['projects', projectId, 'variables'],
				(old) => appendToList(old, envelope.data)
			);
		}
	}));
}

export function useDeleteVariable(projectId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (varId: string) => projectsApi.deleteVariable(projectId, varId),
		onSuccess: (_, varId) => {
			const id = Number(varId);
			queryClient.setQueryData<ApiListEnvelope<ProjectVariableResponse> | undefined>(
				['projects', projectId, 'variables'],
				(old) => removeFromList(old, id)
			);
		}
	}));
}

export function useProjectFunctions(projectId: string | undefined) {
	return createQuery(() => ({
		queryKey: ['projects', projectId, 'functions'],
		queryFn: () => projectsApi.listFunctions(projectId as string),
		enabled: !!projectId,
		...noRefetchQueryOptions
	}));
}

export function useCreateFunction(projectId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: CreateFunctionRequest) =>
			projectsApi.createFunction(projectId, body),
		onSuccess: (envelope: ApiEnvelope<ProjectFunctionResponse>) => {
			queryClient.setQueryData<ApiListEnvelope<ProjectFunctionResponse> | undefined>(
				['projects', projectId, 'functions'],
				(old) => appendToList(old, envelope.data)
			);
		}
	}));
}

export function useUpdateFunction(projectId: string, fnId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (body: UpdateFunctionRequest) =>
			projectsApi.updateFunction(projectId, fnId, body),
		onSuccess: (envelope: ApiEnvelope<ProjectFunctionResponse>) => {
			queryClient.setQueryData<ApiListEnvelope<ProjectFunctionResponse> | undefined>(
				['projects', projectId, 'functions'],
				(old) => appendToList(old, envelope.data)
			);
		}
	}));
}

export function useDeleteFunction(projectId: string) {
	const queryClient = useQueryClient();

	return createMutation(() => ({
		mutationFn: (fnId: string) => projectsApi.deleteFunction(projectId, fnId),
		onSuccess: (_, fnId) => {
			const id = Number(fnId);
			queryClient.setQueryData<ApiListEnvelope<ProjectFunctionResponse> | undefined>(
				['projects', projectId, 'functions'],
				(old) => removeFromList(old, id)
			);
		}
	}));
}
