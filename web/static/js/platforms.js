const rows = document.querySelector('#rows');
const form = document.querySelector('#create');
const error = document.querySelector('.form-error');

function addRow(platform) {
	const row = document.createElement('tr');
	row.append(
		cell('nowrap', platform.id),
		cell('name', text(platform.name)),
		actionCell('Удалить', button => remove(platform, button)),
	);
	rows.append(row);
}

async function load() {
	status('Загрузка…');

	try {
		const page = await api.get('/v1/platforms');
		rows.replaceChildren();
		for (const platform of page.platforms ?? []) addRow(platform);
		status(rows.rows.length ? '' : 'Площадок пока нет');
	} catch (failure) {
		status(failure.message);
	}
}

async function remove(platform, button) {
	button.disabled = true;
	error.textContent = '';

	try {
		await api.delete(`/v1/platforms/${platform.id}`);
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
		await api.post('/v1/platforms', { name: new FormData(form).get('name').trim() });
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
