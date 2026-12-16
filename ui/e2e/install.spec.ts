import { expect, test } from '@playwright/test';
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
