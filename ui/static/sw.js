// glpbuddy's service worker makes the app installable and nothing more: no fetch handler, nothing cached.
self.addEventListener('install', () => self.skipWaiting());
self.addEventListener('activate', (event) => event.waitUntil(self.clients.claim()));
