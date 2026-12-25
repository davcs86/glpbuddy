import { readFile } from 'node:fs/promises';
import { expect, test, type Page } from '@playwright/test';
import { dayLabel } from '@hom3lab/tenant-kit-ui/dates';
import { addMedication, brokenWords, freshMember, hydrated, madridDay } from './glp-setup';

/** The date days from today in Madrid, the zone freshMember's welcome picks, as a date field holds it. */
function madridDate(days: number) {
	return new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(madridDay(days));
}

/** A date field's day as the pages write it. */
const words = (days: number) => dayLabel(madridDay(days), Date.now(), 'Europe/Madrid');

/** Logs a dose of the only (or the named) medication, days from today at 09:00, at the site named (an injection). */
async function doseOn(page: Page, amount: string, days: number, site?: string) {
	await hydrated(page, '/doses/new');
	await page.getByLabel('Amount').fill(amount);
	await page.getByLabel('Date').fill(madridDate(days));
	await page.getByLabel('Time').fill('09:00');
	if (site) {
		await page.getByText('All sites as a list').click();
		await page.getByRole('radio', { name: new RegExp(`^${site},`) }).check();
	}
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/timeline');
}

/** Logs a weight in kg, days from today at 08:00. */
async function weightOn(page: Page, kg: string, days: number) {
	await hydrated(page, '/weight/new');
	await page.getByLabel('Weight (kg)').fill(kg);
	await page.getByLabel('Date').fill(madridDate(days));
	await page.getByLabel('Time').fill('08:00');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/weight');
}

/** Logs one built-in effect, days from today at 10:00. */
async function effectOn(page: Page, name: string, days: number) {
	await hydrated(page, '/side-effects/new');
	await page.getByRole('checkbox', { name, exact: true }).check();
	await page.getByLabel('Date').fill(madridDate(days));
	await page.getByLabel('Time').fill('10:00');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/side-effects');
}

/** The row of the recap by its label. */
const row = (page: Page, label: string) => page.getByRole('main').locator('dt', { hasText: new RegExp(`^${label}$`) }).locator('xpath=following-sibling::dd[1]');

const DOWNLOAD = 'Download as a one-page PDF';

test('too little to recap', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/recap');
	await expect(page.getByRole('heading', { level: 1, name: 'Your recap' })).toBeVisible();
	await expect(page.getByRole('main').getByText('Log a dose and a weight to see your recap.', { exact: true })).toBeVisible();
	await expect(page.getByRole('link', { name: DOWNLOAD })).toHaveCount(0);
	await expect(page.getByRole('button', { name: DOWNLOAD })).toHaveCount(0);
});

test("the recap's facts in order", async ({ browser, page }) => {
	test.setTimeout(120_000);
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	for (const d of [-35, -28]) await doseOn(page, '0.25', d, 'Left thigh');
	for (const d of [-21, -14, -7]) await doseOn(page, '0.5', d, 'Left thigh');
	for (const [kg, d] of [['82', -36], ['81', -20], ['80.5', -1]] as const) await weightOn(page, kg, d);
	await effectOn(page, 'Nausea', -30);
	await effectOn(page, 'Nausea', -20);
	await effectOn(page, 'Fatigue', -10);
	await page.goto('/recap');
	await expect(page.getByRole('heading', { level: 1, name: 'Your recap' })).toBeVisible();
	await expect(page.getByText(`Since ${words(-35)} · 5 weeks`, { exact: true })).toBeVisible();
	await expect(page.getByRole('main').locator('dt')).toHaveText(['Weight', 'Medications', 'Dose steps', 'Sites', 'Side effects']);
	await expect(row(page, 'Weight')).toHaveText('Started at 82 kg · now 80.5 kg · lowest 80.5 kg · change −1.5 kg');
	await expect(row(page, 'Medications')).toHaveText(`Ozempic: first dose ${words(-35)} · 5 doses · now 0.5 mg`);
	await expect(row(page, 'Dose steps')).toHaveText('0.25 mg → 0.5 mg');
	await expect(row(page, 'Sites')).toHaveText('1 of your 8 sites used');
	await expect(row(page, 'Side effects')).toHaveText('Most logged: Nausea 2 · Fatigue 1');
	await expect(page.getByRole('main').getByText('Maintenance', { exact: true })).toHaveCount(0);
	const text = (await page.getByRole('main').innerText()).toLowerCase();
	for (const word of ['great', 'congrat', 'journey', 'on track']) expect(text).not.toContain(word);
});

test('no weight', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -1);
	await page.goto('/recap');
	await expect(row(page, 'Weight')).toHaveText('No weight yet');
	await expect(row(page, 'Side effects')).toHaveText('None logged');
});

test('a value stands beside its label, and under it where its words would break', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -1);
	await weightOn(page, '80.5', -1);
	await effectOn(page, 'Constipation', -1);
	await page.goto('/recap');
	const facts = page.getByRole('main').locator('dl');
	const value = async () => {
		const [label, beside] = [await facts.locator('dt').first().boundingBox(), await facts.locator('dd').first().boundingBox()];
		return beside!.x > label!.x ? 'beside' : beside!.y >= label!.y + label!.height ? 'under' : 'over';
	};
	for (const [width, size, stands] of [[320, 100, 'beside'], [390, 100, 'beside'], [1280, 100, 'beside'], [360, 200, 'under']] as const) {
		expect.soft(await brokenWords(page, facts, width, size), `${width} px, ${size} %`).toEqual([]);
		expect.soft(await value(), `${width} px, ${size} %`).toBe(stands);
	}
});

test('maintenance on', async ({ browser, page }) => {
	test.setTimeout(90_000);
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -1);
	await page.goto('/profile');
	await page.getByLabel('Goal weight (kg)').fill('80');
	await page.getByRole('button', { name: 'Save', exact: true }).click();
	await expect(page.getByText('Profile saved')).toBeVisible();
	await hydrated(page, '/profile');
	await page.getByRole('group', { name: 'Maintenance' }).getByRole('link', { name: 'Turn on…' }).click();
	const sheet = page.getByRole('dialog', { name: 'Turn on maintenance' });
	await sheet.getByRole('button', { name: 'Turn on' }).click();
	await expect(sheet).toBeHidden();
	// The weight form's time is now, so today's entry is never in the future.
	await hydrated(page, '/weight/new');
	await page.getByLabel('Weight (kg)').fill('80');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/weight');
	await page.goto('/recap');
	await expect(row(page, 'Maintenance')).toHaveText('0 weeks · inside the band on 100% of days');
});

test('Download as a one-page PDF', async ({ browser, page }) => {
	test.setTimeout(90_000);
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -3);
	await page.goto('/recap');
	const [download] = await Promise.all([page.waitForEvent('download'), page.getByRole('link', { name: DOWNLOAD }).click()]);
	expect(download.suggestedFilename()).toBe(`glpbuddy-recap-${madridDate(0)}.pdf`);
	expect((await readFile(await download.path())).subarray(0, 5).toString('latin1')).toBe('%PDF-');

	const res = await page.request.get('/recap/pdf');
	expect(res.status()).toBe(200);
	expect(res.headers()['content-type']).toBe('application/pdf');
	expect(res.headers()['content-disposition']).toBe(`attachment; filename="glpbuddy-recap-${madridDate(0)}.pdf"`);
	expect(res.headers()['cache-control']).toBe('no-store');
	expect((await res.body()).subarray(0, 5).toString('latin1')).toBe('%PDF-');
});

test('no link without a session', async ({ browser }) => {
	const context = await browser.newContext();
	const page = await context.newPage();
	const bodies: string[] = [];
	page.on('response', async (r) => {
		if (r.url().includes('/recap/pdf')) bodies.push((await r.body().catch(() => Buffer.alloc(0))).subarray(0, 5).toString('latin1'));
	});
	await page.goto('/recap/pdf');
	await expect(page).toHaveURL(/\/login/);
	expect(bodies).not.toContain('%PDF-');
	await context.close();
});

test('a refusal comes back to the page', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/recap?pdf=running');
	await expect(page.getByText('Another export is being made. Try again in a moment.')).toBeVisible();
	await page.goto('/recap?pdf=failed');
	await expect(page.getByText('Something went wrong on our side. Try again in a moment.')).toBeVisible();
	for (const reason of ['anything', 'constructor', '__proto__']) {
		const res = await page.goto(`/recap?pdf=${reason}`);
		expect(res?.status()).toBe(200);
		await expect(page.getByRole('heading', { level: 1, name: 'Your recap' })).toBeVisible();
		await expect(page.getByRole('alert')).toHaveCount(0);
		await expect(page.getByText('[object Object]')).toHaveCount(0);
	}
});

test('the navigation lists Your recap before Export', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/recap');
	const links = await page.getByRole('navigation', { name: 'Primary' }).getByRole('link').allTextContents();
	const names = links.map((t) => t.trim());
	if (names.includes('Export')) {
		expect(names.indexOf('Export')).toBe(names.indexOf('Your recap') + 1);
		return;
	}
	await page.getByRole('navigation', { name: 'Primary' }).getByRole('button', { name: 'More' }).click();
	const items = (await page.getByRole('dialog', { name: 'More' }).getByRole('link').allTextContents()).map((t) => t.trim());
	expect(items.indexOf('Export')).toBe(items.indexOf('Your recap') + 1);
});

test.describe('without JavaScript', () => {
	test.use({ javaScriptEnabled: false });
	test('the download works as a plain link', async ({ browser, page }) => {
		test.setTimeout(90_000);
		await freshMember(browser, page);
		await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
		await doseOn(page, '0.25', -2);
		await page.goto('/recap');
		const [pdf] = await Promise.all([page.waitForEvent('download'), page.getByRole('link', { name: DOWNLOAD }).click()]);
		expect(pdf.suggestedFilename()).toMatch(/^glpbuddy-recap-\d{4}-\d{2}-\d{2}\.pdf$/);
	});
});
