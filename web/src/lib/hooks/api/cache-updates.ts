import type { ApiListEnvelope } from '$lib/api/api-response.interface';

export function appendToList<T extends { id: number }>(
	old: ApiListEnvelope<T> | undefined,
	item: T
): ApiListEnvelope<T> | undefined {
	if (!old) return old;
	if (old.data.some((row) => row.id === item.id)) {
		return { ...old, data: old.data.map((row) => (row.id === item.id ? item : row)) };
	}
	return {
		...old,
		data: [...old.data, item],
		meta: { total: old.meta.total + 1 }
	};
}

export function removeFromList<T extends { id: number }>(
	old: ApiListEnvelope<T> | undefined,
	id: number
): ApiListEnvelope<T> | undefined {
	if (!old) return old;
	return {
		...old,
		data: old.data.filter((row) => row.id !== id),
		meta: { total: Math.max(0, old.meta.total - 1) }
	};
}
