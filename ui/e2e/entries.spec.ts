import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { formatShortDay } from '../src/lib/dates';
import { addMedication, freshMember, hydrated, madridDay } from './glp-setup';

/** The date days from today in Madrid, the zone freshMember's welcome picks, as a date field holds it. */
const madridDate = (days: number) =>
	new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(madridDay(days));

/** A row's day as it reads: day and month within this year, the year too outside it. */
function dayWords(days: number) {
	const other = madridDate(days).slice(0, 4) !== madridDate(0).slice(0, 4);
	return new Intl.DateTimeFormat('en-GB', {
		timeZone: 'Europe/Madrid',
		day: 'numeric',
		month: 'short',
		year: other ? 'numeric' : undefined
	}).format(madridDay(days));
}

async function weightOn(page: Page, kg: string, days: number) {
	await hydrated(page, '/weight/new');
	await page.getByLabel('Weight (kg)').fill(kg);
	await page.getByLabel('Date').fill(madridDate(days));
	await page.getByLabel('Time').fill('00:00');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/weight');
}

const card = (page: Page, name: string) => page.getByRole('heading', { level: 2, name }).locator('xpath=../..');

/** The left edge of what each row says, after its time. */
const textEdges = (rows: ReturnType<Page['getByRole']>) =>
	rows.evaluateAll((all) => all.map((row) => Math.round(row.querySelectorAll('span')[1].getBoundingClientRect().left)));

test('a row says when as people do, its texts start on one line, and it looks like a way in', async ({
	browser,
	page
}) => {
	await freshMember(browser, page);
	for (const [kg, days] of [['80', -400], ['81', -10], ['82', -1], ['83', 0]] as const) await weightOn(page, kg, days);
	await hydrated(page, '/weight?range=start');
	const rows = card(page, 'Entries').getByRole('link', { name: /kg$/ });
	await expect(rows).toHaveText([
		/^\s*Today 00:00\s+83 kg\s*$/,
		/^\s*Yesterday 00:00\s+82 kg\s*$/,
		new RegExp(`^\\s*${dayWords(-10)} 00:00\\s+81 kg\\s*$`),
		new RegExp(`^\\s*${dayWords(-400)} 00:00\\s+80 kg\\s*$`)
	]);
	expect(new Set(await textEdges(rows)).size, 'one left edge for the values').toBe(1);
	await expect(rows.first().locator('svg[aria-hidden="true"]')).toBeVisible();
	const before = await rows.first().evaluate((row) => getComputedStyle(row).backgroundColor);
	await rows.first().hover();
	expect(await rows.first().evaluate((row) => getComputedStyle(row).backgroundColor)).not.toBe(before);
	expect(await rows.first().evaluate((row) => getComputedStyle(row).textDecorationLine)).toBe('none');

	await hydrated(page, '/');
	const latest = card(page, 'Latest entries').getByRole('link', { name: /kg$/ });
	await expect(latest.first()).toHaveText(/^\s*Today 00:00\s+Weight · 83 kg\s*$/);
	expect(new Set(await textEdges(latest)).size).toBe(1);
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
});

test('this year, which a day leaves out, is the one in the person’s zone', () => {
	const now = Date.now;
	try {
		Date.now = () => Date.parse('2026-12-31T23:30:00Z');
		expect([formatShortDay('2026-12-31', 'Europe/Madrid'), formatShortDay('2027-01-01', 'Europe/Madrid')]).toEqual([
			'31 Dec 2026',
			'1 Jan'
		]);
		expect(formatShortDay('2026-12-31', 'Europe/London')).toBe('31 Dec');
	} finally {
		Date.now = now;
	}
});

test('a time stays in one piece beside a long name at 320 px', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/medications/new');
	await page.getByRole('radio', { name: 'Something else' }).check();
	await page.getByLabel('Name', { exact: true }).fill('Compounded semaglutide with B12, pharmacy vial 5 mg/ml');
	await page.getByRole('radio', { name: 'units' }).check();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/medications');
	await hydrated(page, '/doses/new');
	await page.getByLabel('Amount').fill('20');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/timeline');
	await page.setViewportSize({ width: 320, height: 700 });
	for (const path of ['/timeline', '/']) {
		await page.goto(path);
		const time = page.getByRole('link', { name: /Dose · Compounded/ }).locator('span').first();
		const lines = await time.evaluate((el) => {
			const range = document.createRange();
			range.selectNodeContents(el);
			return new Set([...range.getClientRects()].map((r) => Math.round(r.top))).size;
		});
		expect(lines, `the time on ${path}`).toBe(1);
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), `${path} fits`).toBe(true);
	}
});

test('a skipped dose is no link and has no chevron; the other lists share the row', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await hydrated(page, '/medications');
	await page.getByRole('link', { name: 'Set a schedule Ozempic' }).click();
	await page.getByLabel('Starting').fill(madridDate(2));
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByRole('dialog')).toBeHidden();
	await hydrated(page, '/');
	await page.getByRole('link', { name: 'Skip this dose Ozempic' }).click();
	await page.getByRole('dialog').getByRole('button', { name: 'Skip this dose' }).click();
	await expect(page.getByRole('dialog')).toBeHidden();
	const skipped = card(page, 'Latest entries').getByText('Skipped · Ozempic 0.25 mg');
	await expect(skipped).toBeVisible();
	await expect(card(page, 'Latest entries').getByRole('link', { name: /Skipped/ })).toHaveCount(0);
	await expect(skipped.locator('xpath=..').locator('svg')).toHaveCount(0);

	await hydrated(page, '/side-effects/new');
	await page.getByRole('checkbox', { name: 'Nausea', exact: true }).check();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/side-effects');
	const effect = card(page, 'Entries').getByRole('link', { name: /Nausea/ });
	await expect(effect).toHaveText(/^\s*Today \d\d:\d\d\s+Nausea\s*$/);
	await expect(effect.locator('svg')).toHaveCount(1);

	await hydrated(page, '/intake/new?kind=protein');
	await page.getByLabel('Amount (g)').fill('30');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/intake');
	await expect(card(page, 'Entries today').getByRole('link', { name: /Protein 30 g/ }).locator('svg')).toHaveCount(1);
});
