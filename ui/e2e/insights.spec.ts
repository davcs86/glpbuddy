import { expect, test, type Page } from '@playwright/test';
import { dayLabel } from '@hom3lab/tenant-kit-ui/dates';
import { addMedication, freshMember, hydrated, madridDay } from './glp-setup';

/** The date days from today in Madrid, the zone freshMember's welcome picks, as a date field holds it. */
function madridDate(days: number) {
	return new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(madridDay(days));
}

/** That date as the page writes it. */
const dateWords = (days: number) => dayLabel(madridDay(days), Date.now(), 'Europe/Madrid');

/** Logs a dose of the only (or the named) medication, days from today at 09:00, at the site named (an injection). */
async function doseOn(page: Page, amount: string, days: number, site?: string, medication?: string, asked = false) {
	await hydrated(page, '/doses/new');
	if (medication) await page.getByRole('radio', { name: medication }).check();
	await page.getByLabel('Amount').fill(amount);
	await page.getByLabel('Date').fill(madridDate(days));
	await page.getByLabel('Time').fill('09:00');
	if (site) {
		// Folded once JavaScript runs, open without it.
		const choice = page.getByRole('radio', { name: new RegExp(`^${site},`) });
		if (!(await choice.isVisible())) await page.getByText('All sites as a list').click();
		await choice.check();
	}
	await page.getByRole('button', { name: 'Save' }).click();
	// Without JavaScript the amount of another medication than the one drawn is asked about once.
	if (asked) {
		await expect(page.getByText(/^Check the amount\. It is now for /).first()).toBeVisible();
		await page.getByRole('button', { name: 'Save' }).click();
	}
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

const SENTENCE =
	'These are counts and differences from what you logged. They do not show that one dose or site works better than another.';

/** A block of the page by its heading. */
const block = (page: Page, name: string) => page.getByRole('heading', { level: 2, name }).locator('xpath=../..');

/** Two amounts, four doses each, with weights and a side effect on the way. */
async function record(page: Page) {
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	for (const d of [-63, -56, -49, -42]) await doseOn(page, '0.25', d, 'Left thigh');
	for (const d of [-35, -28, -21, -14]) await doseOn(page, '0.5', d, 'Abdomen, upper left');
	await weightOn(page, '82', -62);
	await weightOn(page, '81', -43);
	await weightOn(page, '80.5', -34);
	await weightOn(page, '80', -15);
	await effectOn(page, 'Nausea', -54);
}

test('progress by dose and by site', async ({ browser, page }) => {
	test.setTimeout(120_000);
	await freshMember(browser, page);
	await record(page);
	await page.goto('/insights');
	await expect(page.getByRole('heading', { level: 1, name: 'Insights' })).toBeVisible();
	await expect(page.getByText(SENTENCE)).toBeVisible();

	const dose = block(page, 'By dose');
	const rows = dose.getByRole('row');
	await expect(rows).toHaveCount(3);
	await expect(dose.getByRole('columnheader', { name: 'Weight at start → end' })).toBeVisible();
	await expect(rows.nth(1)).toContainText('0.25 mg');
	await expect(rows.nth(1).getByRole('cell').nth(0)).toHaveText(`${dateWords(-63)} – ${dateWords(-36)}`);
	await expect(rows.nth(1).getByRole('cell').nth(1)).toHaveText('4');
	await expect(rows.nth(1).getByRole('cell').nth(2)).toHaveText('4');
	await expect(rows.nth(1).getByRole('cell').nth(3)).toContainText('→');
	await expect(rows.nth(1).getByRole('cell').nth(4)).toHaveText(/^[−+]?[\d.]+ kg$/);
	await expect(rows.nth(2)).toContainText('0.5 mg');
	await expect(rows.nth(2).getByRole('cell').nth(0)).toHaveText(`${dateWords(-35)} to today`);
	await expect(rows.nth(2).getByRole('cell').nth(1)).toHaveText('4');
	await expect(rows.nth(2).getByRole('cell').nth(3)).toContainText('→');
	await expect(page.getByRole('main').locator('svg')).toHaveCount(0);

	const sites = block(page, 'By injection site');
	await expect(sites.getByRole('row')).toHaveCount(3);
	await expect(sites.getByRole('row').nth(1)).toContainText('Abdomen, upper left');
	await expect(sites.getByRole('row').nth(1)).toContainText('none logged');
	await expect(sites.getByRole('row').nth(2)).toContainText('Left thigh');
	await expect(sites.getByRole('row').nth(2).getByRole('cell').nth(0)).toHaveText('4');
	await expect(sites.getByRole('row').nth(2)).toContainText('Nausea 1');

	const months = block(page, 'Side effects by month');
	await expect(months.getByRole('listitem')).toHaveCount(1);
	await expect(months.getByRole('listitem')).toHaveText(/^\w+ \d{4}: Nausea 1$/);
	await expect(page.getByText('No doses in this range.')).toHaveCount(0);

	// Below 1024 px every row is a block with all of its figures; from there the table has the room for them.
	for (const width of [360, 768, 1023]) {
		await page.setViewportSize({ width, height: 900 });
		await expect(page.getByRole('table')).toHaveCount(0);
		const periods = dose.getByRole('listitem');
		await expect(periods).toHaveCount(2);
		await expect(periods.nth(0).getByRole('heading', { level: 3 })).toHaveText(
			`0.25 mg ${dateWords(-63)} – ${dateWords(-36)}`
		);
		await expect(periods.nth(0)).toContainText('4 doses in 4 weeks');
		await expect(periods.nth(0)).toContainText('82 kg → 81 kg');
		await expect(periods.nth(0)).toContainText(/−1 kg · −[\d.]+ kg per week/);
		const used = sites.getByRole('listitem');
		await expect(used).toHaveCount(2);
		await expect(used.nth(1).getByRole('heading', { level: 3 })).toHaveText('Left thigh');
		await expect(used.nth(1)).toContainText(`4 injections · last ${dateWords(-42)}`);
		await expect(used.nth(1)).toContainText('Side effects within 7 days after: Nausea 1');
		await expect(used.nth(0)).toContainText('Side effects within 7 days after: none logged');
		expect(await page.evaluate(() => document.documentElement.scrollWidth - innerWidth)).toBeLessThanOrEqual(0);
	}
	await page.setViewportSize({ width: 1024, height: 900 });
	await expect(dose.getByRole('listitem')).toHaveCount(0);
	for (const name of ['By dose', 'By injection site']) {
		const table = page.getByRole('region', { name });
		expect(await table.evaluate((e) => e.scrollWidth - e.clientWidth), name).toBe(0);
	}
});

test('ranges', async ({ browser, page }) => {
	test.setTimeout(120_000);
	await freshMember(browser, page);
	await record(page);
	await page.goto('/insights');
	const nav = page.getByRole('navigation', { name: 'Range' });
	await expect(nav.getByRole('link', { name: '3 months' })).toHaveAttribute('aria-current', 'page');
	await nav.getByRole('link', { name: '6 months' }).click();
	await expect(page).toHaveURL(/\?range=6m$/);
	await expect(block(page, 'By dose').getByRole('row')).toHaveCount(3);
	await nav.getByRole('link', { name: 'All', exact: true }).click();
	await expect(page).toHaveURL(/\?range=start$/);
	await expect(block(page, 'By dose').getByRole('row')).toHaveCount(3);

	await nav.getByRole('link', { name: 'Custom' }).click();
	await expect(page).toHaveURL(/range=custom&from=\d{4}-\d{2}-\d{2}&to=\d{4}-\d{2}-\d{2}$/);
	await page.getByLabel('From').fill(madridDate(-10));
	await page.getByLabel('To').fill(madridDate(-20));
	await page.getByRole('button', { name: 'Show these dates' }).click();
	await expect(page.getByText('Choose a start on or before the end, at most 10 years apart.')).toBeVisible();
	await expect(page.getByRole('heading', { level: 2, name: 'By dose' })).toHaveCount(0);

	await page.getByLabel('From').fill(madridDate(-35));
	await page.getByLabel('To').fill(madridDate(-12));
	await page.getByRole('button', { name: 'Show these dates' }).click();
	await expect(page).toHaveURL(new RegExp(`range=custom&from=${madridDate(-35)}&to=${madridDate(-12)}$`));
	const dose = block(page, 'By dose');
	await expect(dose.getByRole('row')).toHaveCount(2);
	await expect(dose.getByRole('row').nth(1)).toContainText('0.5 mg');
	await expect(dose.getByRole('row').nth(1).getByRole('cell').nth(1)).toHaveText('4');
});

test('two medications offer a choice', async ({ browser, page }) => {
	test.setTimeout(120_000);
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -14, 'Left thigh');
	await addMedication(page, 'Rybelsus (semaglutide, pill)', '3 mg');
	await doseOn(page, '3', -7, undefined, 'Rybelsus');
	await hydrated(page, '/insights');
	const select = page.getByLabel('Medication');
	await expect(select.getByRole('option')).toHaveText(['Ozempic', 'Rybelsus']);
	await expect(block(page, 'By dose').getByRole('row').nth(1)).toContainText('0.25 mg');
	await select.selectOption({ label: 'Rybelsus' });
	await expect(page).toHaveURL(/\?range=3m&medication=/);
	await expect(block(page, 'By dose').getByRole('row').nth(1)).toContainText('3 mg');
	// The injection medication still has its site row; the pill has none of its own.
	await expect(block(page, 'By injection site').getByRole('row')).toHaveCount(2);
});

test('empty states', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/insights');
	await expect(page.getByText('No doses in this range.')).toBeVisible();
	await expect(page.getByText('No side effects in this range.')).toBeVisible();
	await expect(page.getByText('No intake in this range.')).toBeVisible();
	await expect(page.getByRole('heading', { level: 2, name: 'By injection site' })).toHaveCount(0);
	await addMedication(page, 'Rybelsus (semaglutide, pill)', '3 mg');
	await doseOn(page, '3', -3);
	await page.goto('/insights');
	const dose = block(page, 'By dose');
	await expect(dose.getByRole('row')).toHaveCount(2);
	await expect(dose.getByRole('columnheader', { name: 'Weight at start → end' })).toHaveCount(0);
	await expect(page.getByRole('heading', { level: 2, name: 'By injection site' })).toHaveCount(0);
});

test('weekly intake averages state targets and leave out a kind not logged', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/profile');
	await page.getByLabel('Protein (g)').fill('120');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByText('Profile saved')).toBeVisible();
	await page.goto('/intake/new?kind=protein');
	await page.getByLabel('Amount (g)').fill('90');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/intake');
	await page.goto('/insights');
	const sinceMonday = (new Date(madridDay(0)).getUTCDay() + 6) % 7;
	await expect(block(page, 'Intake, weekly averages').getByRole('listitem')).toHaveText(
		`Week of ${dateWords(-sinceMonday)}: protein 90 of 120 g`
	);
});

test('a custom range ending after today stops the last period at today', async ({ browser, page }) => {
	test.setTimeout(120_000);
	await freshMember(browser, page);
	await record(page);
	await page.goto(`/insights?range=custom&from=${madridDate(-63)}&to=${madridDate(30)}`);
	const rows = block(page, 'By dose').getByRole('row');
	await expect(rows).toHaveCount(3);
	await expect(rows.nth(2).getByRole('cell').nth(0)).toHaveText(`${dateWords(-35)} to today`);
	await expect(rows.nth(2).getByRole('cell').nth(2)).toHaveText('5.1');
});

test('a custom start outside 2000 to 2100 shows the range sentence, not an error page', async ({ browser, page }) => {
	await freshMember(browser, page);
	const res = await page.goto(`/insights?range=custom&from=0099-09-01&to=${madridDate(0)}`);
	expect(res?.status()).toBe(200);
	await expect(page.getByText('Choose a start on or before the end, at most 10 years apart.')).toBeVisible();
});

test('the phone tab bar shows Insights as a primary entry', async ({ browser, page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await freshMember(browser, page);
	const nav = page.getByRole('navigation', { name: 'Primary' });
	await expect(nav.getByRole('link', { name: 'Insights' })).toBeVisible();
});

test.describe('without JavaScript', () => {
	test.use({ javaScriptEnabled: false });
	test('the range links and forms work', async ({ browser, page }) => {
		test.setTimeout(120_000);
		await freshMember(browser, page);
		await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
		await doseOn(page, '0.25', -14, 'Left thigh');
		await addMedication(page, 'Rybelsus (semaglutide, pill)', '3 mg');
		await doseOn(page, '3', -7, undefined, 'Rybelsus', true);
		await page.goto('/insights');
		await page.getByRole('navigation', { name: 'Range' }).getByRole('link', { name: 'All', exact: true }).click();
		await expect(page).toHaveURL(/\?range=start$/);
		await expect(page.getByRole('heading', { level: 2, name: 'By dose' })).toBeVisible();
		await page.getByRole('navigation', { name: 'Range' }).getByRole('link', { name: 'Custom' }).click();
		await page.getByLabel('From').fill(madridDate(-30));
		await page.getByLabel('To').fill(madridDate(-1));
		await page.getByRole('button', { name: 'Show these dates' }).click();
		await expect(page).toHaveURL(new RegExp(`range=custom&from=${madridDate(-30)}&to=${madridDate(-1)}`));
		await page.getByLabel('Medication').selectOption({ label: 'Rybelsus' });
		await page.getByRole('button', { name: 'Show', exact: true }).click();
		await expect(page).toHaveURL(/medication=/);
		await expect(block(page, 'By dose').getByRole('row').nth(1)).toContainText('3 mg');
	});
});

/** The latest Monday on or before today and the Monday of the same date 5 or 6 years earlier, as dates; both stay inside "All". */
function mondaysSharingALabel(): [string, string] {
	const DAY = 86_400_000;
	const today = Date.parse(`${madridDate(0)}T00:00:00Z`);
	const iso = (ms: number) => new Date(ms).toISOString().slice(0, 10);
	for (let back = 0; back < 3000; back++) {
		const recent = new Date(today - back * DAY);
		if (recent.getUTCDay() !== 1) continue;
		for (const years of [5, 6]) {
			const older = Date.UTC(recent.getUTCFullYear() - years, recent.getUTCMonth(), recent.getUTCDate());
			const same = new Date(older);
			if (same.getUTCDate() === recent.getUTCDate() && same.getUTCDay() === 1 && (today - older) / DAY <= 3650)
				return [iso(older), iso(recent.getTime())];
		}
	}
	throw new Error('no two Mondays share a label');
}

test('weeks of the same date in two years both render, hydrated, with no console error', async ({ browser, page }) => {
	test.setTimeout(120_000);
	const errors: string[] = [];
	page.on('pageerror', (e) => errors.push(e.message));
	page.on('console', (m) => m.type() === 'error' && errors.push(m.text()));
	await freshMember(browser, page);
	await addMedication(page, 'Rybelsus (semaglutide, pill)', '3 mg');
	// Two Mondays of the same date, 5 or 6 years apart: the older week has its year.
	const [older, recent] = mondaysSharingALabel();
	const label = new RegExp(`^Week of ${Number(recent.slice(8))} \\w{3}( \\d{4})?: protein 50 g$`);
	for (const date of [older, recent]) {
		await page.goto('/intake/new?kind=protein');
		await page.getByLabel('Amount (g)').fill('50');
		await page.getByLabel('Date').fill(date);
		await page.getByLabel('Time').fill('12:00');
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page).toHaveURL('/intake');
	}
	await hydrated(page, '/doses/new');
	await page.getByLabel('Amount').fill('3');
	await page.getByLabel('Date').fill(older);
	await page.getByLabel('Time').fill('09:00');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/timeline');
	await page.goto('/insights?range=start');
	await page.waitForLoadState('networkidle');
	await expect(block(page, 'Intake, weekly averages').getByRole('listitem')).toHaveText([label, label]);
	await page.getByRole('link', { name: '6 months' }).click();
	await expect(page).toHaveURL(/range=6m/);
	expect(errors).toEqual([]);
});
