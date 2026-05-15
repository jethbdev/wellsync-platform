import axios from 'axios';
import { PUBLIC_BASE_URL } from '$env/static/public'

const axiosInstance = axios.create({
	baseURL: PUBLIC_BASE_URL,
	headers: {
		'Content-Type': 'application/json'
	},
	withCredentials: true
});

export default axiosInstance;
