const rows = document.querySelector('#rows');
const form = document.querySelector('#create');
const error = document.querySelector('.form-error');

function addRow(executor) {
	const row = document.createElement('tr');
	row.append(
		cell('name', text(executor.name)),
		cell('nowrap', moment(executor.createdAt)),
		actionCell('Новый ключ', button => rotate(executor, button)),
		actionCell('Удалить', button => remove(executor, button)),
	);
	rows.append(row);
}

async function load() {
	status('Загрузка…');

	try {
		const page = await api.get('/v1/executors');
		rows.replaceChildren();
		for (const executor of page.executors ?? []) addRow(executor);
		status(rows.rows.length ? '' : 'Исполнителей пока нет');
	} catch (failure) {
		status(failure.message);
	}
}

async function rotate(executor, button) {
	button.disabled = true;
	error.textContent = '';

	try {
		const created = await api.post(`/v1/executors/${executor.id}/api-key`);
		secret(`Новый ключ исполнителя «${executor.name}». Скопируйте его, повторно он не покажется.`, created.apiKey);
	} catch (failure) {
		error.textContent = failure.message;
	} finally {
		button.disabled = false;
	}
}

async function remove(executor, button) {
	button.disabled = true;
	error.textContent = '';

	try {
		await api.delete(`/v1/executors/${executor.id}`);
		await load();
	} catch (failure) {
		error.textContent = failure.message;
		button.disabled = false;
	}
}

form.addEventListener('submit', async event => {
	event.preventDefault();
	error.textContent = '';

	const button = form.querySelector('button');
	button.disabled = true;

	try {
		const created = await api.post('/v1/executors', { name: new FormData(form).get('name').trim() });
		secret(`Ключ исполнителя «${created.name}». Скопируйте его, повторно он не покажется.`, created.apiKey);
		form.reset();
		await load();
	} catch (failure) {
		error.textContent = failure.message;
	} finally {
		button.disabled = false;
	}
});

if (requireAuth()) {
	renderSession();
	load();
}
