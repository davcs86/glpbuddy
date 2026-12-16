import { expect, test, type Browser, type BrowserContext, type Page, type Worker } from '@playwright/test';
import { freshMember } from './glp-setup';

test('the web app manifest, its icons and the service worker answer without a session', async ({ request }) => {
	const manifest = await request.get('/manifest.webmanifest');
	expect(manifest.status()).toBe(200);
	const body = await manifest.json();
	expect(body).toMatchObject({ name: 'glpbuddy', start_url: '/', display: 'standalone' });
	const sizes = body.icons.map((i: { sizes: string; purpose?: string }) => `${i.sizes} ${i.purpose ?? 'any'}`);
	expect(sizes).toEqual(['192x192 any', '512x512 any', '512x512 maskable']);
	for (const icon of body.icons as { src: string }[]) {
		const res = await request.get(icon.src);
		expect(res.status(), icon.src).toBe(200);
		expect(res.headers()['content-type'], icon.src).toBe('image/png');
	}
	const sw = await request.get('/sw.js');
	expect(sw.status()).toBe(200);
	expect(sw.headers()['content-type']).toContain('javascript');
});

test('the app links its manifest and registers the service worker', async ({ browser, page }) => {
	await freshMember(browser, page);
	await expect(page.locator('link[rel="manifest"]')).toHaveAttribute('href', '/manifest.webmanifest');
	const script = await page.evaluate(async () => (await navigator.serviceWorker.ready).active?.scriptURL ?? '');
	expect(new URL(script).pathname).toBe('/sw.js');
});

// Headless Chromium never shows a notification: the checks read what the worker passes to showNotification, and the
// window calls a click makes are recorded, not performed.
type Dispatchable = Event & { waitUntil: (p: Promise<unknown>) => void };
type WorkerGlobals = {
	PushEvent: new (type: string, init: { data?: string }) => Dispatchable;
	ExtendableEvent: new (type: string) => Dispatchable;
	registration: { showNotification(title: string, options?: object): Promise<void> };
	clients: { openWindow(url: string): Promise<unknown>; matchAll(options: object): Promise<unknown[]> };
	WindowClient: { prototype: { focus(): Promise<unknown>; navigate(url: string): Promise<unknown> } };
};

async function controlledWorker(browser: Browser, context: BrowserContext, page: Page): Promise<Worker> {
	await freshMember(browser, page);
	await page.evaluate(async () => {
		await navigator.serviceWorker.ready;
		if (navigator.serviceWorker.controller) return;
		await new Promise((r) => navigator.serviceWorker.addEventListener('controllerchange', r, { once: true }));
	});
	return context.serviceWorkers()[0] ?? (await context.waitForEvent('serviceworker'));
}

for (const [name, data] of [
	['a payload naming a child', '{"title":"Mia"}'],
	['no payload', undefined]
] as const) {
	test(`a push with ${name} shows "Dose due" and nothing else`, async ({ browser, context, page }) => {
		const worker = await controlledWorker(browser, context, page);
		const { shown, pending } = await worker.evaluate(async (data) => {
			const g = globalThis as unknown as WorkerGlobals;
			const shown: { title: string; options: object | undefined }[] = [];
			g.registration.showNotification = (title, options) => (shown.push({ title, options }), Promise.resolve());
			const pending: Promise<unknown>[] = [];
			const event = new g.PushEvent('push', data === undefined ? {} : { data });
			event.waitUntil = (p) => void pending.push(p);
			globalThis.dispatchEvent(event);
			await Promise.all(pending);
			return { shown, pending: pending.length };
		}, data);
		expect(pending).toBe(1);
		expect(shown).toEqual([{ title: 'Dose due', options: { icon: '/icons/icon-192.png' } }]);
	});
}

test('a notification click opens Home', async ({ browser, context, page }) => {
	const worker = await controlledWorker(browser, context, page);
	const click = (windows: boolean, navigates = true) =>
		worker.evaluate(async ([windows, navigates]) => {
			const g = globalThis as unknown as WorkerGlobals;
			const calls: string[] = [];
			Object.defineProperty(g.clients, 'openWindow', {
				configurable: true,
				value: (url: string) => (calls.push(`open ${url}`), Promise.resolve(null))
			});
			if (!windows) Object.defineProperty(g.clients, 'matchAll', { configurable: true, value: () => Promise.resolve([]) });
			g.WindowClient.prototype.focus = function () {
				calls.push('focus');
				return Promise.resolve(this);
			};
			g.WindowClient.prototype.navigate = function (url: string) {
				calls.push(`navigate ${url}`);
				return navigates ? Promise.resolve(null) : Promise.reject(new Error('navigate refused'));
			};
			let closed = 0;
			const pending: Promise<unknown>[] = [];
			const event = new g.ExtendableEvent('notificationclick');
			Object.defineProperty(event, 'notification', { value: { close: () => void closed++ } });
			event.waitUntil = (p) => void pending.push(p);
			globalThis.dispatchEvent(event);
			await Promise.all(pending);
			return { calls, closed };
		}, [windows, navigates] as const);
	// The window case first: the other leaves matchAll answering none.
	expect(await click(true)).toEqual({ calls: ['focus', 'navigate /'], closed: 1 });
	expect(await click(true, false)).toEqual({ calls: ['focus', 'navigate /', 'open /'], closed: 1 });
	expect(await click(false)).toEqual({ calls: ['open /'], closed: 1 });
});
