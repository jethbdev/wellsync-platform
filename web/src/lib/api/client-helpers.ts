export function ensureData<T>(data: T | undefined, message: string): T {
	if (data === undefined || data === null) {
		throw new Error(message);
	}
	return data;
}
