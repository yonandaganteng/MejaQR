import { defineEnvVars } from '@sveltejs/kit/env';

export const variables = defineEnvVars({
	PUBLIC_API_URL: {
		public: true,
		description: 'Base URL REST API Go MejaQR',
		schema: (value) => (value?.trim() ? value.trim() : 'http://localhost:8080/api/v1')
	}
});
