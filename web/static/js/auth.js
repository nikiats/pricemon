const form = document.querySelector('.auth-form');
const error = document.querySelector('.form-error');

function show(message) {
	error.textContent = message;
}

async function send(path, login, password) {
	const response = await fetch(path, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ login, password }),
	});

	if (response.ok) return response;

	let code = '';
	try { code = (await response.json()).code; } catch {}

	const messages = {
		unauthorized: 'Неверный логин или пароль',
		invalid_json: 'Заполните все поля',
	};
	throw new Error(messages[code] ?? 'Что-то пошло не так, попробуйте позже');
}

form.addEventListener('submit', async event => {
	event.preventDefault();
	show('');

	const data = new FormData(form);
	const login = data.get('login').trim();
	const password = data.get('password');

	const button = form.querySelector('button');
	button.disabled = true;

	try {

		const response = await send('/v1/sessions', login, password);
		const created = await response.json();
		session.save(created.accessToken, login);
		location.href = '/menu';
	} catch (failure) {
		show(failure.message);
	} finally {
		button.disabled = false;
	}
});
