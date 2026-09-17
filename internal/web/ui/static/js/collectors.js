const rows = document.querySelector('#rows');
const form = document.querySelector('#create');
const error = document.querySelector('.form-error');
const platformSelect = document.querySelector('#platforms');

const platformNames = new Map();

function addRow(collector) {
	const row = document.createElement('tr');
	row.append(
		cell('name', text(collector.name)),
		cell('nowrap', text(platformNames.get(collector.platformId))),
		cell('nowrap', moment(collector.createdAt)),
		actionCell('Новый ключ', button => rotate(collector, button)),
		actionCell('Удалить', button => remove(collector, button)),
	);
	rows.append(row);
}

async function loadPlatforms() {
	const page = await api.get('/v1/platforms');
	const platforms = page.platforms ?? [];

	platformNames.clear();
	platformSelect.replaceChildren();

	for (const platform of platforms) {
		platformNames.set(platform.id, platform.name);

		const option = document.createElement('option');
		option.value = platform.id;
		option.textContent = platform.name;
		platformSelect.append(option);
	}
}

async function load() {
	status('Загрузка…');

	try {
		await loadPlatforms();

		const page = await api.get('/v1/collectors');
		rows.replaceChildren();
		for (const collector of page.collectors ?? []) addRow(collector);
		status(rows.rows.length ? '' : 'Сборщиков пока нет');
	} catch (failure) {
		status(failure.message);
	}
}

async function rotate(collector, button) {
	button.disabled = true;
	error.textContent = '';

	try {
		const created = await api.post(`/v1/collectors/${collector.id}/api-key`);
		secret(`Новый ключ сборщика «${collector.name}». Скопируйте его, повторно он не покажется.`, created.apiKey);
	} catch (failure) {
		error.textContent = failure.message;
	} finally {
		button.disabled = false;
	}
}

async function remove(collector, button) {
	button.disabled = true;
	error.textContent = '';

	try {
		await api.delete(`/v1/collectors/${collector.id}`);
		await load();
	} catch (failure) {
		error.textContent = failure.message;
		button.disabled = false;
	}
}

form.addEventListener('submit', async event => {
	event.preventDefault();
	error.textContent = '';

	const data = new FormData(form);
	const button = form.querySelector('button');
	button.disabled = true;

	try {
		const created = await api.post('/v1/collectors', {
			platformId: Number(data.get('platformId')),
			name: data.get('name').trim(),
		});
		secret(`Ключ сборщика «${created.name}». Скопируйте его, повторно он не покажется.`, created.apiKey);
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
