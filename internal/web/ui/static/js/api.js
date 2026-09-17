const errorMessages = {
	name_taken: 'Такое имя уже занято',
	platform_name_taken: 'Такая площадка уже есть',
	unknown_platform: 'Площадка не найдена',
	duplicate_offer: 'Предложение указано дважды',
	invalid_request: 'Некорректные данные',
	invalid_json: 'Заполните все поля',
	not_found: 'Не найдено',
	forbidden: 'Недостаточно прав',
	lease_expired: 'Аренда задачи истекла',
	upstream_unavailable: 'Внутренний сервис недоступен',
};

async function request(method, path, body) {
	const options = { method, headers: { ...authHeaders() } };
	if (body !== undefined) {
		options.headers['Content-Type'] = 'application/json';
		options.body = JSON.stringify(body);
	}

	const response = await fetch(path, options);

	if (response.status === 401) {
		session.clear();
		location.replace('/login');
		throw new Error('Сессия истекла');
	}

	if (!response.ok) {
		let code = '';
		try { code = (await response.json()).code; } catch {}
		throw new Error(errorMessages[code] ?? 'Что-то пошло не так, попробуйте позже');
	}

	return response.status === 204 ? null : response.json();
}

const api = {
	get: path => request('GET', path),
	post: (path, body) => request('POST', path, body),
	put: (path, body) => request('PUT', path, body),
	delete: path => request('DELETE', path),
};
