/** Shared options so queries stay static unless you explicitly invalidate elsewhere. */
export const noRefetchQueryOptions = {
	refetchOnWindowFocus: false,
	refetchOnReconnect: false,
	refetchOnMount: false
} as const;
