const form = document.querySelector('#settings');
const error = document.querySelector('.form-error');

const fields = [
	'minimumProfit',
	'maximumBuyPrice',
	'maximumDealAgeSecs',
	'maximumConcurrentTrades',
	'taskLeaseSecs',
];

async function load() {
	status('Загрузка…');

	try {
		const settings = await api.get('/v1/settings');
		for (const field of fields) form.elements[field].value = settings[field];
		status('');
	} catch (failure) {
		status(failure.message);
	}
}

form.addEventListener('submit', async event => {
	event.preventDefault();
	error.textContent = '';
	status('');

	const button = form.querySelector('button');
	button.disabled = true;

	const body = {};
	for (const field of fields) body[field] = Number(form.elements[field].value);

	try {
		const updated = await api.put('/v1/settings', body);
		for (const field of fields) form.elements[field].value = updated[field];
		status('Сохранено');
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
