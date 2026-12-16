// glpbuddy's service worker makes the app installable and shows "Dose due"; no fetch handler, nothing cached.
self.addEventListener('install', () => self.skipWaiting());
self.addEventListener('activate', (event) => event.waitUntil(self.clients.claim()));

// A reminder says "Dose due" and nothing more: the payload is never read.
self.addEventListener('push', (event) =>
	event.waitUntil(self.registration.showNotification('Dose due', { icon: '/icons/icon-192.png' }))
);

self.addEventListener('notificationclick', (event) => {
	event.notification.close();
	event.waitUntil(
		self.clients.matchAll({ type: 'window', includeUncontrolled: true }).then((windows) => {
			const open = windows.find((w) => 'focus' in w);
			if (!open) return self.clients.openWindow('/');
			return Promise.resolve()
				.then(() => open.focus())
				.then((w) => (w ?? open).navigate('/'))
				.catch(() => self.clients.openWindow('/'));
		})
	);
});
