async function showAdminLink() {
	try {
		const user = await api.get('/v1/users/me');
		if (user.admin) document.querySelector('#admin-link').hidden = false;
	} catch {}
}

if (requireAuth()) {
	renderSession();
	showAdminLink();
}
