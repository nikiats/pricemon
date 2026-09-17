const PAGE_SIZE = 100;

const rows = document.querySelector('#rows');
const loadMore = document.querySelector('#load-more');

let offset = 0;
let loading = false;

function statusCell(task) {
	const labels = {
		pending: 'ждёт',
		leased: 'в работе',
		completed: 'выполнена',
		failed: 'провалена',
	};

	const element = cell(`nowrap status-${task.status}`, labels[task.status] ?? task.status);
	if (task.error) element.title = task.error;
	return element;
}

function addRows(tasks) {
	for (const task of tasks) {
		const row = document.createElement('tr');
		row.append(
			cell('nowrap', task.id),
			cell('nowrap', task.tradeId),
			cell('nowrap', task.action === 'buy' ? 'купить' : 'продать'),
			cell('name', text(task.itemName)),
			cell('nowrap', text(task.platformName)),
			cell('prices', number(task.price)),
			statusCell(task),
			cell('nowrap', moment(task.createdAt)),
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
		const page = await api.get(`/v1/tasks?${query}`);
		const tasks = page.tasks ?? [];

		addRows(tasks);
		offset += tasks.length;

		loadMore.hidden = tasks.length < PAGE_SIZE;
		status(rows.rows.length ? '' : 'Задач пока нет');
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
