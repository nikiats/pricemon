const PAGE_SIZE = 100;
const SKU_CODE_KEY = 'skuDisplayFunction';
const DEFAULT_SKU_CODE = 'function process(sku) {\n\n}';

const rows = document.querySelector('#rows');
const loadMore = document.querySelector('#load-more');
const skuDialog = document.querySelector('#sku-dialog');
const skuCode = document.querySelector('#sku-code');
const skuError = document.querySelector('#sku-error');
const skuDisplayError = document.querySelector('#sku-display-error');

let offset = 0;
let loading = false;
let processSKU = null;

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
	const element = cell('nowrap', sku);
	element.dataset.sku = sku;
	element.title = sku;
	if (!processSKU) return element;

	try {
		element.textContent = formatSKU(processSKU, sku);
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
document.querySelector('#sku-settings').addEventListener('click', openSKUSettings);
document.querySelector('#sku-form').addEventListener('submit', saveSKUSettings);
document.querySelector('#sku-reset').addEventListener('click', resetSKUSettings);
document.querySelector('#sku-cancel').addEventListener('click', () => skuDialog.close());

if (requireAuth()) {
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
