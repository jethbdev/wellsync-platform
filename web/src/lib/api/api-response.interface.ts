/** Matches Go `ListMeta` */
export type ListMeta = {
	total: number;
};

/** Single-resource envelope: `{ "data": T }` */
export type ApiEnvelope<T> = {
	data: T;
};

/** List envelope: `{ "data": T[], "meta": { "total": n } }` */
export type ApiListEnvelope<T> = {
	data: T[];
	meta: ListMeta;
};

/** Same shape as a single-resource HTTP body (`{ data: T }`). */
export type ApiResponse<T> = ApiEnvelope<T>;
