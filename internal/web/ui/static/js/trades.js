const PAGE_SIZE = 100;

const rows = document.querySelector('#rows');
const form = document.querySelector('#reset');
const error = document.querySelector('.form-error');
const loadMore = document.querySelector('#load-more');

let offset = 0;
let loading = false;

function platformsCell(trade) {
	const element = document.createElement('td');
	element.className = 'platforms';
	element.append(text(trade.buyPlatform));

	const arrow = document.createElement('span');
	arrow.className = 'arrow';
	arrow.textContent = '→';
	element.append(arrow, text(trade.sellPlatform));

	return element;
}

function statusCell(trade) {
	const labels = {
		buying: 'покупка',
		selling: 'продажа',
		completed: 'завершена',
		failed: 'провалена',
	};

	const element = cell(`nowrap status-${trade.status}`, labels[trade.status] ?? trade.status);
	if (trade.error) element.title = trade.error;
	return element;
}

function addRows(trades) {
	for (const trade of trades) {
		const row = document.createElement('tr');
		row.append(
			cell('nowrap', trade.id),
			cell('name', text(trade.itemName)),
			platformsCell(trade),
			cell('prices', `${number(trade.buyPrice)} → ${number(trade.sellPrice)}`),
			cell(`difference ${trade.profit > 0 ? 'positive' : trade.profit < 0 ? 'negative' : ''}`, number(trade.profit)),
			statusCell(trade),
			cell('nowrap', moment(trade.createdAt)),
		);
		rows.append(row);
	}
}

async function load() {
	if (loading) return;

	loading = true;
	loadMore.disabled = true;
	status('Загрузка…');

	try {
		const query = new URLSearchParams({ limit: PAGE_SIZE, offset });
		const page = await api.get(`/v1/trades?${query}`);
		const trades = page.trades ?? [];

		addRows(trades);
		offset += trades.length;

		loadMore.hidden = trades.length < PAGE_SIZE;
		status(rows.rows.length ? '' : 'Сделок пока нет');
	} catch (failure) {
		status(failure.message);
		loadMore.hidden = offset === 0;
	} finally {
		loading = false;
		loadMore.disabled = false;
	}
}

function reload() {
	offset = 0;
	rows.replaceChildren();
	return load();
}

form.addEventListener('submit', async event => {
	event.preventDefault();
	error.textContent = '';

	const button = form.querySelector('button');
	button.disabled = true;

	try {
		await api.delete('/v1/trades/active');
		await reload();
	} catch (failure) {
		error.textContent = failure.message;
	} finally {
		button.disabled = false;
	}
});

loadMore.addEventListener('click', load);

if (requireAuth()) {
	renderSession();
	load();
}
