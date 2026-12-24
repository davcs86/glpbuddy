import { readFile } from 'node:fs/promises';
import { expect, test, type Page } from '@playwright/test';
import { addMedication, freshMember, hydrated, madridDay } from './glp-setup';

/** The date days from today in Madrid, the zone freshMember's welcome picks, as a date field holds it. */
function madridDate(days: number) {
	return new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(madridDay(days));
}

/** Logs one dose of the only medication, days from today at 09:00. */
async function doseOn(page: Page, amount: string, days: number) {
	await hydrated(page, '/doses/new');
	await page.getByLabel('Amount').fill(amount);
	await page.getByLabel('Date').fill(madridDate(days));
	await page.getByLabel('Time').fill('09:00');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/timeline');
}

const BUSY = 'Another export is being made. Try again in a moment.';

/** The bytes of a download that has finished. */
async function bytesOf(download: { path(): Promise<string> }) {
	return readFile(await download.path());
}

test('the page and its defaults', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/export');
	await expect(page.getByRole('heading', { level: 1, name: 'Export' })).toBeVisible();
	await expect(page.getByRole('heading', { level: 2, name: 'A PDF for your care team' })).toBeVisible();
	await expect(page.getByRole('heading', { level: 2, name: 'All your data' })).toBeVisible();
	await expect(page.getByLabel('From', { exact: true })).toHaveValue(madridDate(-89));
	await expect(page.getByLabel('To', { exact: true })).toHaveValue(madridDate(0));
	await expect(page.getByText('A range of at most 366 days.', { exact: true })).toBeVisible();
	for (const name of [
		'Medications and schedules',
		'Dose history',
		'Weight',
		'Side effects',
		'Intake',
		'Estimated level'
	])
		await expect(page.getByRole('checkbox', { name, exact: true })).toBeChecked();
	await expect(page.getByRole('checkbox', { name: 'Include my notes' })).not.toBeChecked();
	await expect(page.getByRole('radio', { name: 'JSON, one file' })).toBeChecked();
	await expect(page.getByRole('radio', { name: 'CSV, one file per table in a ZIP' })).not.toBeChecked();
	await expect(page.getByText('Everything you recorded, as files you can keep.')).toBeVisible();
	await expect(page.getByText('This is your own copy. glpbuddy cannot load it back in.')).toBeVisible();
	await expect(page.getByRole('button', { name: 'Download PDF' })).toBeVisible();
	await expect(page.getByRole('button', { name: 'Download my data' })).toBeVisible();
});

test('Download PDF', async ({ browser, page }) => {
	test.setTimeout(90_000);
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -3);
	await page.goto('/export');
	const from = madridDate(-89);
	const to = madridDate(0);
	const [download] = await Promise.all([
		page.waitForEvent('download'),
		page.getByRole('button', { name: 'Download PDF' }).click()
	]);
	expect(download.suggestedFilename()).toBe(`glpbuddy-${from}-${to}.pdf`);
	expect((await bytesOf(download)).subarray(0, 5).toString('latin1')).toBe('%PDF-');

	const res = await page.request.get(`/export/pdf?from=${from}&to=${to}&sections=doses&sections=weight&notes=1`);
	expect(res.status()).toBe(200);
	expect(res.headers()['content-type']).toBe('application/pdf');
	expect(res.headers()['content-disposition']).toBe(`attachment; filename="glpbuddy-${from}-${to}.pdf"`);
	expect(res.headers()['cache-control']).toBe('no-store');
	expect((await res.body()).subarray(0, 5).toString('latin1')).toBe('%PDF-');
});

test('Download my data as JSON and as CSV', async ({ browser, page }) => {
	test.setTimeout(90_000);
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -3);
	await page.goto('/export');
	const today = madridDate(0);

	const [json] = await Promise.all([
		page.waitForEvent('download'),
		page.getByRole('button', { name: 'Download my data' }).click()
	]);
	expect(json.suggestedFilename()).toBe(`glpbuddy-record-${today}.json`);
	const record = JSON.parse((await bytesOf(json)).toString('utf8'));
	expect(record.schema_version).toBe(1);
	expect(record.tables.doses).toHaveLength(1);

	await page.getByRole('radio', { name: 'CSV, one file per table in a ZIP' }).check();
	const [zip] = await Promise.all([
		page.waitForEvent('download'),
		page.getByRole('button', { name: 'Download my data' }).click()
	]);
	expect(zip.suggestedFilename()).toBe(`glpbuddy-record-${today}.zip`);
	const bytes = await bytesOf(zip);
	expect([...bytes.subarray(0, 4)]).toEqual([0x50, 0x4b, 0x03, 0x04]);
	expect(bytes.toString('latin1')).toContain('doses.csv');

	for (const [format, type, ext] of [
		['json', 'application/json', 'json'],
		['csv', 'application/zip', 'zip']
	]) {
		const res = await page.request.get(`/export/data?format=${format}`);
		expect(res.status()).toBe(200);
		expect(res.headers()['content-type']).toBe(type);
		expect(res.headers()['content-disposition']).toBe(`attachment; filename="glpbuddy-record-${today}.${ext}"`);
		expect(res.headers()['cache-control']).toBe('no-store');
	}
});

test('refusals keep the values', async ({ browser, page }) => {
	test.setTimeout(90_000);
	await freshMember(browser, page);
	await page.goto('/export');
	const submit = async (from: string, to: string) => {
		await page.getByLabel('From', { exact: true }).fill(from);
		await page.getByLabel('To', { exact: true }).fill(to);
		await page.getByRole('button', { name: 'Download PDF' }).click();
	};

	await submit(madridDate(-5), madridDate(-10));
	await expect(page).toHaveURL(/pdf=order/);
	await expect(page.getByText('Choose an end on or after the start.')).toBeVisible();
	await expect(page.getByLabel('From', { exact: true })).toHaveValue(madridDate(-5));
	await expect(page.getByLabel('To', { exact: true })).toHaveValue(madridDate(-10));

	await submit(madridDate(-366), madridDate(0));
	await expect(page).toHaveURL(/pdf=too_long/);
	await expect(page.getByText('Choose a range of at most 366 days.')).toBeVisible();
	await expect(page.getByLabel('From', { exact: true })).toHaveValue(madridDate(-366));

	await page.getByLabel('From', { exact: true }).fill(madridDate(-30));
	for (const name of ['Medications and schedules', 'Dose history', 'Weight', 'Side effects', 'Intake', 'Estimated level'])
		await page.getByRole('checkbox', { name, exact: true }).uncheck();
	await page.getByRole('button', { name: 'Download PDF' }).click();
	await expect(page).toHaveURL(/pdf=no_sections/);
	await expect(page.getByText('Choose at least one section.')).toBeVisible();
	await expect(page.getByRole('checkbox', { name: 'Weight', exact: true })).not.toBeChecked();
	await expect(page.getByLabel('From', { exact: true })).toHaveValue(madridDate(-30));

	await page.getByLabel('From', { exact: true }).fill('');
	await page.getByRole('button', { name: 'Download PDF' }).click();
	await expect(page).toHaveURL(/pdf=dates/);
	await expect(page.getByText('Enter a date')).toBeVisible();

	await page.goto('/export?pdf=running');
	await expect(page.getByText(BUSY)).toBeVisible();
	await page.goto('/export?data=running');
	await expect(page.getByText(BUSY)).toBeVisible();
	await page.goto('/export?data=failed');
	await expect(page.getByText('Something went wrong on our side. Try again in a moment.')).toBeVisible();
});

test('a reason that is not one of ours shows no refusal and does not break the page', async ({ browser, page }) => {
	await freshMember(browser, page);
	for (const query of ['pdf=constructor', 'pdf=toString', 'data=__proto__', 'data=hasOwnProperty']) {
		const res = await page.goto(`/export?${query}`);
		expect(res?.status()).toBe(200);
		await expect(page.getByRole('heading', { level: 1, name: 'Export' })).toBeVisible();
		await expect(page.getByRole('alert')).toHaveCount(0);
		await expect(page.getByText('[object Object]')).toHaveCount(0);
	}
});

test('a PDF range outside 2000 to 2100 is refused as a date', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/export');
	await page.getByLabel('From', { exact: true }).fill('0099-09-01');
	await page.getByLabel('To', { exact: true }).fill('0099-09-05');
	await page.getByRole('button', { name: 'Download PDF' }).click();
	await expect(page).toHaveURL(/pdf=dates/);
	await expect(page.getByText('Enter a date')).toBeVisible();
});

test('Profile links here, and the navigation lists Export after Your recap', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/profile');
	await page.getByRole('main').getByRole('link', { name: 'Export', exact: true }).click();
	await expect(page).toHaveURL('/export');
	const links = await page.getByRole('navigation', { name: 'Primary' }).getByRole('link').allTextContents();
	const names = links.map((t) => t.trim());
	expect(names.indexOf('Export')).toBe(names.indexOf('Your recap') + 1);
});

test.describe('without JavaScript', () => {
	test.use({ javaScriptEnabled: false });
	test('downloads work as plain forms', async ({ browser, page }) => {
		test.setTimeout(90_000);
		await freshMember(browser, page);
		await page.goto('/export');
		const [pdf] = await Promise.all([
			page.waitForEvent('download'),
			page.getByRole('button', { name: 'Download PDF' }).click()
		]);
		expect(pdf.suggestedFilename()).toMatch(/^glpbuddy-\d{4}-\d{2}-\d{2}-\d{4}-\d{2}-\d{2}\.pdf$/);
		const [data] = await Promise.all([
			page.waitForEvent('download'),
			page.getByRole('button', { name: 'Download my data' }).click()
		]);
		expect(data.suggestedFilename()).toMatch(/^glpbuddy-record-\d{4}-\d{2}-\d{2}\.json$/);
	});
});
