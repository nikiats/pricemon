const text = value => (value === null || value === undefined || value === '' ? '—' : String(value));

function number(value) {
	if (value === null || value === undefined) return '—';
	return new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 2 }).format(Number(value));
}

function moment(value) {
	if (!value) return '—';
	return new Date(value).toLocaleString('ru-RU', { dateStyle: 'short', timeStyle: 'medium' });
}

function cell(className, content) {
	const element = document.createElement('td');
	if (className) element.className = className;
	element.textContent = content;
	return element;
}

function actionCell(label, handler) {
	const element = document.createElement('td');
	const button = document.createElement('button');
	button.type = 'button';
	button.className = 'quiet';
	button.textContent = label;
	button.addEventListener('click', () => handler(button));
	element.append(button);
	return element;
}

function status(message) {
	const holder = document.querySelector('#status');
	if (holder) holder.textContent = message;
}

function secret(title, value) {
	const holder = document.querySelector('#secret');
	if (!holder) return;
	holder.innerHTML = '';
	if (!value) return;

	const caption = document.createElement('b');
	caption.textContent = title;
	holder.append(caption, document.createTextNode(value));
}
