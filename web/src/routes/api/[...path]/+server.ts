import { API_URL } from '$env/static/private';

export async function proxyRequest({ request, params }) {
	const url = `${API_URL}/api/v1/${params.path}`;
	const headers = new Headers(request.headers);
	headers.delete('host');
	return fetch(url, {
		method: request.method,
		headers,
		body: request.body,
		credentials: 'include'
	});
}

export const GET = proxyRequest;
export const POST = proxyRequest;
export const PATCH = proxyRequest;
export const DELETE = proxyRequest;
