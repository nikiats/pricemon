const TOKEN_KEY = 'accessToken';
const LOGIN_KEY = 'login';

const session = {
	token: () => localStorage.getItem(TOKEN_KEY),
	login: () => localStorage.getItem(LOGIN_KEY),
	save(token, login) {
		localStorage.setItem(TOKEN_KEY, token);
		localStorage.setItem(LOGIN_KEY, login);
	},
	clear() {
		localStorage.removeItem(TOKEN_KEY);
		localStorage.removeItem(LOGIN_KEY);
	},
};

function authHeaders() {
	const token = session.token();
	return token ? { Authorization: `Bearer ${token}` } : {};
}

function requireAuth() {
	if (session.token()) return true;
	location.replace('/login');
	return false;
}

function renderSession() {
	const holder = document.querySelector('#current-user');
	if (holder) holder.textContent = session.login() ?? '';

	const button = document.querySelector('#logout');
	if (!button) return;

	button.addEventListener('click', async () => {
		try {
			await fetch('/v1/sessions/current', { method: 'DELETE', headers: authHeaders() });
		} catch {}
		session.clear();
		location.href = '/';
	});
}
