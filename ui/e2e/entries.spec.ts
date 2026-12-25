import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { clock, dayHeading, dayLabel, when } from './kit-dates';
import { addMedication, freshMember, hydrated, madridDay } from './glp-setup';

/** The date days from today in Madrid, the zone freshMember's welcome picks, as a date field holds it. */
const madridDate = (days: number) =>
	new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(madridDay(days));

/** A day as it reads, and midnight of it. */
const dayWords = (days: number) => dayLabel(madridDay(days), Date.now(), 'Europe/Madrid');
const whenWords = (days: number) => when(madridDay(days), Date.now(), 'Europe/Madrid').replace(/\d\d:\d\d$/, '00:00');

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
		/^\s*00:00\s+83 kg\s*$/,
		/^\s*Yesterday 00:00\s+82 kg\s*$/,
		new RegExp(`^\\s*${whenWords(-10)}\\s+81 kg\\s*$`),
		new RegExp(`^\\s*${whenWords(-400)}\\s+80 kg\\s*$`)
	]);
	expect(new Set(await textEdges(rows)).size, 'one left edge for the values').toBe(1);
	await expect(rows.first().locator('svg[aria-hidden="true"]')).toBeVisible();
	const before = await rows.first().evaluate((row) => getComputedStyle(row).backgroundColor);
	await rows.first().hover();
	expect(await rows.first().evaluate((row) => getComputedStyle(row).backgroundColor)).not.toBe(before);
	expect(await rows.first().evaluate((row) => getComputedStyle(row).textDecorationLine)).toBe('none');

	await page.goto(`/timeline?from=${madridDate(-10)}&to=${madridDate(0)}`);
	await expect(page.getByRole('main').getByRole('heading', { level: 2 })).toHaveText(['Today', 'Yesterday', dayWords(-10)]);

	await hydrated(page, '/');
	const latest = card(page, 'Latest entries').getByRole('link', { name: /kg$/ });
	await expect(latest.first()).toHaveText(/^\s*00:00\s+Weight · 83 kg\s*$/);
	expect(new Set(await textEdges(latest)).size).toBe(1);
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
});

test('a date has one form, in the person’s zone', () => {
	const zone = 'Europe/Madrid';
	const now = Date.parse('2026-12-31T23:30:00Z');
	const words = (at: string, z = zone, from = now) => when(Date.parse(at), from, z);
	expect(words('2026-12-31T23:10:00Z')).toBe('00:10');
	expect(words('2026-12-31T22:59:00Z')).toBe('Yesterday 23:59');
	// Over New Year a time keeps its clock while its day lies at most 30 days back.
	expect(words('2026-12-30T08:37:00Z')).toBe('30 Dec 2026, 09:37');
	expect(words('2026-12-01T23:00:00Z')).toBe('2 Dec 2026, 00:00');
	expect(words('2026-12-01T22:59:00Z')).toBe('1 Dec 2026');
	expect(words('2026-12-31T08:37:00Z', zone, Date.parse('2027-01-30T22:59:00Z'))).toBe('31 Dec 2026, 09:37');
	expect(words('2026-12-31T08:37:00Z', zone, Date.parse('2027-01-30T23:00:00Z'))).toBe('31 Dec 2026');
	expect(words('2027-01-04T08:37:00Z')).toBe('4 Jan, 09:37');
	const summer = Date.parse('2026-09-30T12:00:00Z');
	expect(words('2026-09-22T07:37:00Z', zone, summer)).toBe('22 Sep, 09:37');
	expect(words('2025-09-22T07:37:00Z', zone, summer)).toBe('22 Sep 2025');
	expect(words('2027-01-04T08:37:00Z', zone, summer)).toBe('4 Jan 2027, 09:37');
	expect(clock(now, zone)).toBe('00:30');
	// A day leaves out this year, which is the one in the zone; a calendar date is that day in every zone.
	expect([dayLabel('2026-12-31', now, zone), dayLabel('2027-01-01', now, zone)]).toEqual(['31 Dec 2026', '1 Jan']);
	expect(dayLabel('2026-12-31', now, 'Europe/London')).toBe('31 Dec');
	expect(dayLabel('2026-12-31', now, 'Pacific/Pago_Pago')).toBe('31 Dec');
	expect(['2026-12-30', '2026-12-31', '2027-01-01', '2027-01-02'].map((d) => dayHeading(d, now, zone))).toEqual([
		'30 Dec 2026',
		'Yesterday',
		'Today',
		'Tomorrow'
	]);
});

test('a time stays in one piece with a long name at 320 px', async ({ browser, page }) => {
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

test('no word of a side effect’s row breaks at 320 px, nor at 360 px with 200 % text', async ({ browser, page }) => {
	await freshMember(browser, page);
	await hydrated(page, '/side-effects/new');
	await page.getByRole('checkbox', { name: 'Constipation', exact: true }).check();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/side-effects');
	const row = card(page, 'Entries').getByRole('link', { name: /Constipation/ });
	for (const [width, size] of [[320, 100], [360, 100], [360, 200]] as const) {
		await page.setViewportSize({ width, height: 800 });
		await page.evaluate((percent) => (document.documentElement.style.fontSize = `${percent}%`), size);
		const broken = await row.evaluate((el) => {
			// The longest a time gets: one of the last days of a year, in January.
			el.querySelector('span')!.textContent = '29 Dec 2026, 09:37';
			return [...el.querySelectorAll('span')].flatMap((span) => {
				const node = [...span.childNodes].find((n) => n.nodeType === Node.TEXT_NODE)!;
				return [...node.textContent!.matchAll(/\S+/g)].flatMap((word) => {
					const range = document.createRange();
					range.setStart(node, word.index);
					range.setEnd(node, word.index + word[0].length);
					return new Set([...range.getClientRects()].map((r) => Math.round(r.top))).size > 1 ? [word[0]] : [];
				});
			});
		});
		expect(broken, `${width} px, ${size} %`).toEqual([]);
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), `${width} px fits`).toBe(true);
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
	await expect(effect).toHaveText(/^\s*\d\d:\d\d\s+Nausea\s*$/);
	await expect(effect.locator('svg')).toHaveCount(1);

	await hydrated(page, '/intake/new?kind=protein');
	await page.getByLabel('Amount (g)').fill('30');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/intake');
	await expect(card(page, 'Entries today').getByRole('link', { name: /Protein 30 g/ }).locator('svg')).toHaveCount(1);
});
