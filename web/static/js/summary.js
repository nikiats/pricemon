const PAGE_SIZE = 100;

const rows = document.querySelector('#rows');
const loadMore = document.querySelector('#load-more');

let offset = 0;
let loading = false;

function difference(buy, sell) {
	if (buy === null || sell === null) return { value: '—', className: '' };

	const amount = Number(sell) - Number(buy);
	return {
		value: `${amount > 0 ? '+' : ''}${number(amount)}`,
		className: amount > 0 ? 'positive' : amount < 0 ? 'negative' : '',
	};
}

function platformsCell(deal) {
	const element = document.createElement('td');
	element.className = 'platforms';
	element.append(text(deal.buyPlatform?.name));

	const arrow = document.createElement('span');
	arrow.className = 'arrow';
	arrow.textContent = '→';
	element.append(arrow, text(deal.sellPlatform?.name));

	return element;
}

function itemCell(item) {
	const element = document.createElement('td');
	element.className = 'name';

	const info = document.createElement('span');
	info.className = 'item-sku';
	info.textContent = 'ⓘ';
	info.title = `SKU: ${text(item?.sku)}`;
	info.tabIndex = 0;
	info.setAttribute('aria-label', info.title);

	element.append(info, document.createTextNode(text(item?.name)));
	return element;
}

function addRows(deals) {
	for (const deal of deals) {
		const delta = difference(deal.buyPrice, deal.sellPrice);
		const row = document.createElement('tr');

		row.append(
			itemCell(deal.item),
			platformsCell(deal),
			cell('prices', `${number(deal.buyPrice)} → ${number(deal.sellPrice)}`),
			cell(`difference ${delta.className}`, delta.value),
			cell('nowrap', moment(deal.actualAt)),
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
		const page = await api.get(`/v1/deals?${query}`);
		const deals = page.deals ?? [];

		addRows(deals);
		offset += deals.length;

		loadMore.hidden = deals.length < PAGE_SIZE;
		status(rows.rows.length ? '' : 'Сделки не найдены');
	} catch (failure) {
		status(failure.message);
		loadMore.hidden = offset === 0;
	} finally {
		loading = false;
		loadMore.disabled = false;
	}
}

loadMore.addEventListener('click', load);

if (requireAuth()) {
	renderSession();
	load();
}
