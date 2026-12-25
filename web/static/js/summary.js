const PAGE_SIZE = 100;
const SKU_CODE_KEY = 'skuDisplayFunction';
const MAX_AGE_KEY = 'summaryMaxAgeSeconds';
const REFRESH_INTERVAL_KEY = 'summaryRefreshInterval';
const DEFAULT_SKU_CODE = 'function process(sku) {\n\n}';

const rows = document.querySelector('#rows');
const loadMore = document.querySelector('#load-more');
const loadTrigger = document.querySelector('#load-trigger');
const maxAgeInput = document.querySelector('#max-age');
const refreshInterval = document.querySelector('#refresh-interval');
const skuDialog = document.querySelector('#sku-dialog');
const skuCode = document.querySelector('#sku-code');
const skuError = document.querySelector('#sku-error');
const skuDisplayError = document.querySelector('#sku-display-error');

let offset = 0;
let loading = false;
let processSKU = null;
let maxAge = '';
let hasMore = true;
let generation = 0;
let refreshTimer = null;
const observer = new IntersectionObserver(entries => {
	if (entries.some(entry => entry.isIntersecting)) load();
}, { rootMargin: '400px' });

// compileSKU создает функцию отображения SKU из введенного кода.
function compileSKU(code) {
	const process = new Function(`"use strict";\n${code}\nreturn typeof process === "function" ? process : null;`)();
	if (typeof process !== 'function') {
		throw new Error('Объявите функцию process(sku)');
	}
	return process;
}

// formatSKU проверяет результат функции отображения.
function formatSKU(process, sku) {
	const result = process(sku);
	if (typeof result !== 'string') {
		throw new Error('Функция должна возвращать строку');
	}
	return result;
}

// applySKUCode проверяет код и обновляет все показанные SKU.
function applySKUCode(code) {
	const process = compileSKU(code);
	const cells = Array.from(rows.querySelectorAll('[data-sku]'));
	const formatted = cells.map(element => formatSKU(process, element.dataset.sku));
	if (cells.length === 0) formatSKU(process, '');

	localStorage.setItem(SKU_CODE_KEY, code);
	processSKU = process;
	for (let i = 0; i < cells.length; i++) {
		cells[i].textContent = formatted[i];
	}
	skuDisplayError.textContent = '';
}

// skuCell отображает SKU с учетом сохраненной функции.
function skuCell(sku) {
	const element = document.createElement('td');
	element.className = 'nowrap';
	const label = document.createElement('span');
	label.dataset.sku = sku;
	label.title = sku;
	label.textContent = sku;
	const button = document.createElement('button');
	button.type = 'button';
	button.className = 'copy-sku';
	button.title = 'Скопировать SKU';
	button.setAttribute('aria-label', 'Скопировать SKU');
	button.innerHTML = '<svg viewBox="0 0 24 24" aria-hidden="true"><rect x="8" y="8" width="12" height="12" rx="1"></rect><path d="M16 8V5a1 1 0 0 0-1-1H5a1 1 0 0 0-1 1v10a1 1 0 0 0 1 1h3"></path></svg>';
	button.addEventListener('click', async () => {
		try {
			if (navigator.clipboard && window.isSecureContext) {
				await navigator.clipboard.writeText(sku);
			} else {
				const input = document.createElement('textarea');
				input.value = sku;
				input.style.position = 'fixed';
				input.style.opacity = '0';
				document.body.append(input);
				try {
					input.select();
					if (!document.execCommand('copy')) throw new Error('copy failed');
				} finally {
					input.remove();
				}
			}
			status('SKU скопирован');
		} catch {
			status('Не удалось скопировать SKU');
		}
	});
	element.append(label, button);
	if (!processSKU) return element;

	try {
		label.textContent = formatSKU(processSKU, sku);
	} catch (error) {
		skuDisplayError.textContent = `Ошибка обработки SKU: ${error?.message ?? String(error)}`;
	}
	return element;
}

// openSKUSettings открывает редактор сохраненной функции.
function openSKUSettings() {
	skuCode.value = localStorage.getItem(SKU_CODE_KEY) ?? DEFAULT_SKU_CODE;
	skuError.textContent = '';
	skuDialog.showModal();
}

// saveSKUSettings проверяет и сохраняет функцию отображения.
function saveSKUSettings(event) {
	event.preventDefault();
	try {
		applySKUCode(skuCode.value);
		skuDialog.close();
	} catch (error) {
		skuError.textContent = `Ошибка: ${error?.message ?? String(error)}`;
	}
}

// resetSKUSettings возвращает исходное отображение SKU.
function resetSKUSettings() {
	localStorage.removeItem(SKU_CODE_KEY);
	processSKU = null;
	for (const element of rows.querySelectorAll('[data-sku]')) {
		element.textContent = element.dataset.sku;
	}
	skuDisplayError.textContent = '';
	skuDialog.close();
}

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

function addRows(deals) {
	for (const deal of deals) {
		const delta = difference(deal.buyPrice, deal.sellPrice);
		const row = document.createElement('tr');

		row.append(
			skuCell(text(deal.item?.sku)),
			platformsCell(deal),
			cell('prices', `[${number(deal.buyQuantity)}] ${number(deal.buyPrice)} → [${number(deal.sellQuantity)}] ${number(deal.sellPrice)}`),
			cell(`difference ${delta.className}`, delta.value),
			cell('nowrap', moment(deal.actualAt)),
		);
		rows.append(row);
	}
}

async function load() {
	if (loading || !hasMore) return;

	loading = true;
	const requestGeneration = generation;
	observer.unobserve(loadTrigger);
	loadMore.disabled = true;
	loadMore.hidden = true;
	status('Загрузка…');

	try {
		const query = new URLSearchParams({ limit: PAGE_SIZE, offset });
		if (maxAge !== '') query.set('maxAgeSeconds', maxAge);
		const page = await api.get(`/v1/deals?${query}`);
		if (requestGeneration !== generation) return;
		const deals = page.deals ?? [];

		addRows(deals);
		offset += deals.length;

		hasMore = deals.length === PAGE_SIZE;
		status(rows.rows.length ? '' : 'Сделки не найдены');
	} catch (failure) {
		if (requestGeneration !== generation) return;
		status(failure.message);
		loadMore.hidden = false;
	} finally {
		loading = false;
		loadMore.disabled = false;
		if (requestGeneration !== generation) {
			load();
		} else if (hasMore && loadMore.hidden) {
			observer.observe(loadTrigger);
		}
	}
}

// refresh перезагружает уже показанные страницы, сохраняя их при ошибке.
async function refresh() {
	if (loading) return;
	if (offset === 0) {
		hasMore = true;
		load();
		return;
	}

	loading = true;
	const requestGeneration = generation;
	const target = offset;
	let newOffset = 0;
	let more = true;
	const refreshed = [];
	observer.unobserve(loadTrigger);
	loadMore.disabled = true;
	try {
		while (newOffset < target && more) {
			const query = new URLSearchParams({ limit: PAGE_SIZE, offset: newOffset });
			if (maxAge !== '') query.set('maxAgeSeconds', maxAge);
			const page = await api.get(`/v1/deals?${query}`);
			if (requestGeneration !== generation) return;
			const deals = page.deals ?? [];
			refreshed.push(...deals);
			newOffset += deals.length;
			more = deals.length === PAGE_SIZE;
		}
		rows.replaceChildren();
		addRows(refreshed);
		offset = newOffset;
		hasMore = more;
		loadMore.hidden = true;
		status(rows.rows.length ? '' : 'Сделки не найдены');
	} catch (failure) {
		if (requestGeneration !== generation) return;
		status(failure.message);
	} finally {
		loading = false;
		loadMore.disabled = false;
		if (requestGeneration !== generation) {
			load();
		} else if (hasMore && loadMore.hidden) {
			observer.observe(loadTrigger);
		}
	}
}

function setRefreshInterval() {
	clearInterval(refreshTimer);
	const seconds = Number(refreshInterval.value);
	localStorage.setItem(REFRESH_INTERVAL_KEY, refreshInterval.value);
	refreshTimer = seconds > 0 ? setInterval(refresh, seconds * 1000) : null;
}

loadMore.addEventListener('click', load);
refreshInterval.addEventListener('change', setRefreshInterval);
document.querySelector('#age-form').addEventListener('submit', event => {
	event.preventDefault();
	maxAge = maxAgeInput.value;
	if (maxAge === '') localStorage.removeItem(MAX_AGE_KEY);
	else localStorage.setItem(MAX_AGE_KEY, maxAge);
	generation++;
	offset = 0;
	hasMore = true;
	rows.replaceChildren();
	observer.unobserve(loadTrigger);
	load();
});
document.querySelector('#sku-settings').addEventListener('click', openSKUSettings);
document.querySelector('#sku-form').addEventListener('submit', saveSKUSettings);
document.querySelector('#sku-reset').addEventListener('click', resetSKUSettings);
document.querySelector('#sku-cancel').addEventListener('click', () => skuDialog.close());

if (requireAuth()) {
	const savedInterval = localStorage.getItem(REFRESH_INTERVAL_KEY);
	if (['0', '1', '5', '10'].includes(savedInterval)) refreshInterval.value = savedInterval;
	setRefreshInterval();
	const savedAge = localStorage.getItem(MAX_AGE_KEY);
	if (savedAge !== null && /^\d+$/.test(savedAge) && Number(savedAge) <= 2147483647) {
		maxAgeInput.value = savedAge;
		maxAge = savedAge;
	}
	const savedCode = localStorage.getItem(SKU_CODE_KEY);
	if (savedCode) {
		try {
			processSKU = compileSKU(savedCode);
		} catch (error) {
			skuDisplayError.textContent = `Ошибка обработки SKU: ${error?.message ?? String(error)}`;
		}
	}
	renderSession();
	load();
}
