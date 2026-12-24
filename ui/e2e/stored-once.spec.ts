import { expect, test, type Page } from '@playwright/test';
import { addMedication, freshMember, hydrated } from './glp-setup';

// A form that adds an entry carries a key, and one key stores one entry (design spec 6.1).

const ALREADY = 'This was already saved, with the values from before your change. You can change it in the list.';

/** The next post to path is stored, and its answer is lost. */
async function lose(page: Page, path: string) {
	let lost = false;
	await page.route(
		(url) => url.pathname === path,
		async (route) => {
			if (lost || route.request().method() !== 'POST') return route.fallback();
			lost = true;
			await route.fetch();
			await route.abort();
		}
	);
}

/** Opens a link's sheet. */
async function sheetOf(page: Page, name: string) {
	await page.getByRole('link', { name, exact: true }).first().click();
	const sheet = page.getByRole('dialog', { name, exact: true });
	await expect(sheet.getByRole('button', { name: 'Save', exact: true })).toBeVisible();
	return sheet;
}

const entries = (page: Page) =>
	page.getByRole('heading', { level: 2, name: 'Entries' }).locator('xpath=../..').getByRole('link');

test('a dose whose answer was lost is stored once when it is saved again', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await hydrated(page, '/');
	await lose(page, '/doses/new');
	await page.getByRole('link', { name: /^Log dose/ }).first().click();
	const sheet = page.getByRole('dialog', { name: 'Log dose' });
	await sheet.getByRole('button', { name: 'Save', exact: true }).click();
	await expect(sheet.getByRole('alert')).toContainText("We can't tell whether it worked.");
	await sheet.getByRole('button', { name: 'Save', exact: true }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByText('Dose logged')).toBeVisible();
	await hydrated(page, '/timeline');
	await expect(page.getByRole('link', { name: /Dose · Ozempic/ })).toHaveCount(1);
});

test('a weight changed after its answer was lost is told as saved before; the page shows it once the sheet closes', async ({
	browser,
	page
}) => {
	await freshMember(browser, page);
	await hydrated(page, '/weight');
	await lose(page, '/weight/new');
	const sheet = await sheetOf(page, 'Add weight');
	await sheet.getByLabel('Weight (kg)').fill('80');
	await sheet.getByRole('button', { name: 'Save', exact: true }).click();
	await expect(sheet.getByRole('alert')).toContainText("We can't tell whether it worked.");
	await sheet.getByLabel('Weight (kg)').fill('81');
	await sheet.getByRole('button', { name: 'Save', exact: true }).click();
	await expect(sheet.getByRole('alert')).toContainText(ALREADY);
	await expect(sheet.getByLabel('Weight (kg)')).toHaveValue('81');
	await page.keyboard.press('Escape');
	await expect(sheet).toBeHidden();
	await expect(entries(page)).toHaveCount(1);
	await expect(entries(page)).toContainText('80 kg');

	// The next form is another entry.
	const next = await sheetOf(page, 'Add weight');
	await next.getByLabel('Weight (kg)').fill('80');
	await next.getByRole('button', { name: 'Save', exact: true }).click();
	await expect(next).toBeHidden();
	await expect(entries(page)).toHaveCount(2);
});

test('a water button whose answer was lost shows what is stored; the next press adds more', async ({ browser, page }) => {
	await freshMember(browser, page);
	await hydrated(page, '/intake');
	await lose(page, '/intake');
	await page.getByRole('button', { name: '+250 ml' }).click();
	await expect(page.getByRole('alert')).toContainText("We can't tell whether it worked.");
	await expect(page.getByText('Water 250 ml', { exact: true }).first()).toBeVisible();
	await page.getByRole('button', { name: '+250 ml' }).click();
	await expect(page.getByText('Water 500 ml', { exact: true })).toBeVisible();
});

test.describe('without JavaScript', () => {
	test.use({ javaScriptEnabled: false });

	test('two posts of one form store one entry of each kind, and the form comes back with its key', async ({
		browser,
		page
	}) => {
		await freshMember(browser, page);
		await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
		const today = new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(Date.now());
		const at = { date: today, time: '00:01' };
		const forms: [string, Record<string, string>][] = [
			['/doses/new', { amount: '0.25', site: 'not_sure', ...at }],
			['/weight/new', { weight: '80', ...at }],
			['/side-effects/new', { effect: 'nausea', severity: 'mild', ...at }],
			['/intake/new?kind=water', { amount: '300', ...at }]
		];
		const origin = new URL(page.url()).origin;
		for (const [path, values] of forms) {
			await page.goto(path);
			const form = await page
				.locator('form[method=post i]:has([name=idempotency-key])')
				.evaluate((f: HTMLFormElement) => Object.fromEntries([...new FormData(f)].map(([k, v]) => [k, String(v)])));
			expect(form['idempotency-key'], path).toMatch(/^[\w-]{22,64}$/);
			const post = (changed = {}) =>
				page.request.post(path, { form: { ...form, ...values, ...changed }, headers: { origin, accept: 'text/html' }, maxRedirects: 0 });
			const stored = await Promise.all([post(), post()]);
			expect(stored.map((r) => r.status()), path).toEqual([303, 303]);
			const other = await post({ time: '00:02' });
			expect(other.status(), path).toBe(409);
			const html = await other.text();
			expect(html, path).toContain(ALREADY);
			expect(html, path).toContain(form['idempotency-key']);
		}
		await page.goto('/timeline');
		await expect(page.getByRole('link', { name: / · / })).toHaveCount(4);
	});
});
