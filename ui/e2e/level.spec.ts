import { expect, test, type Page } from '@playwright/test';
import { dayLabel } from '../src/lib/dates';
import { addMedication, createMember, freshMember, hydrated, madridDay, signInMember, welcome } from './glp-setup';

/** The date days from today in Madrid, the zone freshMember's welcome picks, as a date field holds it. */
function madridDate(days: number) {
	return new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(madridDay(days));
}

/** Logs a dose of the only (or the named) medication on its own page, days from today at 09:00. */
async function doseOn(page: Page, amount: string, days: number, medication?: string) {
	await hydrated(page, '/doses/new');
	if (medication) await page.getByRole('radio', { name: medication }).check();
	await page.getByLabel('Amount').fill(amount);
	await page.getByLabel('Date').fill(madridDate(days));
	await page.getByLabel('Time').fill('09:00');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/timeline');
}

const DISCLAIMER =
	'Estimated from the doses you logged and published averages for this medication. It is not a measurement of your body and not medical advice.';

test('the level page draws a curve, its numbers and how it is worked out', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/level');
	await expect(page.getByRole('heading', { level: 1, name: 'Estimated level' })).toBeVisible();
	await expect(page.getByText('No doses yet, so there is nothing to estimate.')).toBeVisible();
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -7);
	await doseOn(page, '0.5', -1);
	await page.goto('/level');
	await expect(page.getByText(DISCLAIMER)).toBeVisible();
	await expect(page.getByRole('img', { name: /^Estimated level from \d+ \w{3}( \d{4})? to \d+ \w{3}\b(?! \d)/ })).toBeVisible();
	await expect(page.getByText(/^Ozempic: about [\d.]+ mg$/)).toBeVisible();
	await expect(page.getByRole('heading', { name: 'Peaks and troughs in this range' })).toBeVisible();
	await expect(page.getByText(/^Peak [\d.]+ mg on /)).toBeVisible();
	await expect(page.getByText(/^Lowest [\d.]+ mg on /)).toBeVisible();
	await page.getByText('Chart data').click();
	const table = page.getByRole('region', { name: 'Chart data' });
	await expect(table.getByRole('columnheader', { name: 'Now' })).toBeVisible();
	await expect(table.getByRole('row')).toHaveCount(2);
	await page.getByText('How this is worked out').click();
	await expect(
		page.getByText(
			'Each dose is assumed to be absorbed and then cleared at steady rates, using two published averages for Ozempic: a half-life of 168 hours and a time to peak of 48 hours.'
		)
	).toBeVisible();
	await expect(page.getByText(/^Source: OZEMPIC .*, 12\.3, revised 5\/2026\. Catalogue version 1\.$/)).toBeVisible();
	await expect(
		page.getByText('It does not know your weight, your kidneys, where you injected or what you ate.')
	).toBeVisible();
});

test('two medications draw as a percentage of each one’s peak', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -3);
	await page.goto('/medications/new');
	await page.getByRole('radio', { name: 'Something else' }).check();
	await page.getByLabel('Name', { exact: true }).fill('My pen');
	await page.getByRole('radio', { name: 'Injection', exact: true }).check();
	await page.getByRole('radio', { name: 'units' }).check();
	await page.getByLabel('Half-life, in hours').fill('24');
	await page.getByLabel('Time to peak, in hours').fill('6');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/medications');
	await doseOn(page, '20', -1, 'My pen');
	await page.goto('/level');
	await expect(page.getByText("% of each medication’s peak in this range")).toBeVisible();
	const legend = page.getByRole('list', { name: 'Legend' });
	await expect(legend.getByText('Ozempic')).toBeVisible();
	await expect(legend.getByText('My pen')).toBeVisible();
	await expect(page.getByText(/^Ozempic: about [\d.]+ mg$/)).toBeVisible();
	await expect(page.getByText(/^My pen: about [\d.]+ units$/)).toBeVisible();
});

/** Sets a schedule of days for the medication named, from its last dose. */
async function scheduled(page: Page, name: string, days: string, start: number) {
	await page.goto('/medications');
	await page.getByRole('link', { name: `Set a schedule ${name}` }).click();
	await page.getByLabel('Every (days)').fill(days);
	await page.getByLabel('Starting').fill(madridDate(start));
	await page.getByLabel('At', { exact: true }).fill('09:00');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/medications');
}

test('several curves are told apart by number, shape and tone, and the planned lines name theirs', async ({ browser, page }) => {
	test.setTimeout(90_000);
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -10);
	await doseOn(page, '0.25', -3);
	await page.goto('/level');
	const chart = page.getByRole('img', { name: /^Estimated level from/ });
	const legend = page.getByRole('list', { name: 'Legend' });
	// One curve has its shape, and needs no number.
	await expect(chart.locator('[data-shape]')).toHaveCount(2);
	await expect(page.locator('[data-number]')).toHaveCount(0);

	await addMedication(page, 'Mounjaro (tirzepatide, injection)', '2.5 mg');
	await doseOn(page, '2.5', -2, 'Mounjaro');
	await addMedication(page, 'Rybelsus (semaglutide, pill)', '3 mg');
	await doseOn(page, '3', -1, 'Rybelsus');
	await scheduled(page, 'Ozempic', '7', -3);
	await scheduled(page, 'Mounjaro', '3', -2);
	for (const path of ['/level', '/']) {
		await page.goto(path);
		const drawing = page.getByRole('img', { name: /^Estimated level/ });
		await expect(drawing.locator('text[data-number]')).toHaveText(['1', '2', '3']);
		const numbers = await legend.getByRole('listitem').filter({ has: page.locator('[data-number]') }).allInnerTexts();
		expect(numbers.map((t) => t.replace(/\s+/g, ' ').trim()), path).toEqual(['1 Ozempic', '2 Mounjaro', '3 Rybelsus']);
		const marks = await legend.locator('[data-shape]').evaluateAll((all) =>
			all.map((e) => ({ shape: e.getAttribute('d'), tone: getComputedStyle(e).fill }))
		);
		expect(new Set(marks.map((m) => m.shape)).size, path).toBe(3);
		expect(new Set(marks.map((m) => m.tone)).size, path).toBe(3);
		// No two numbers of a column meet, none leaves the drawing, and the one without a plan stands right of now.
		const boxes = await drawing.locator('text[data-number]').evaluateAll((all) =>
			all.map((e) => {
				const b = (e as SVGTextElement).getBBox();
				return { left: b.x, right: b.x + b.width, middle: b.y + b.height / 2 };
			})
		);
		expect(boxes[0].left).toBe(boxes[1].left);
		expect(Math.abs(boxes[0].middle - boxes[1].middle)).toBeGreaterThanOrEqual(11.9);
		expect(boxes[2].left).toBeLessThan(boxes[0].left);
		expect(Math.max(...boxes.map((b) => b.right))).toBeLessThanOrEqual(320);
		const size = await drawing.locator('text[data-number]').first().getAttribute('font-size');
		expect(size).toBe('12');
	}

	await page.goto('/level');
	const now = page.getByRole('heading', { level: 2, name: 'Now', exact: true }).locator('xpath=../..').getByRole('paragraph');
	await expect(now).toHaveText([/^1\s*Ozempic: about /, /^2\s*Mounjaro: about /, /^3\s*Rybelsus: about /]);
	const planned = page.getByRole('heading', { level: 2, name: 'Planned' }).locator('xpath=../..').getByRole('paragraph');
	const line = (number: string, name: string, days: number, dose: string) =>
		new RegExp(
			`^${number}\\s*${name} · ${dayLabel(madridDay(days), Date.now(), 'Europe/Madrid')}: about [\\d.]+ mg if you take ${dose} mg on time$`
		);
	const [first, second] = [line('2', 'Mounjaro', 1, '2\\.5'), line('1', 'Ozempic', 4, '0\\.25')];
	await expect(planned.first()).toHaveText(first);
	await expect(planned.filter({ hasText: 'Ozempic' }).first()).toHaveText(second);
	// The lines follow the dates.
	const order = await planned.allInnerTexts();
	const last = order.findIndex((t) => t.includes('Ozempic'));
	expect(last).toBeGreaterThan(0);
});

test('markers of daily doses leave the curve to be seen', async ({ browser, page }) => {
	test.setTimeout(90_000);
	await freshMember(browser, page);
	await addMedication(page, 'Rybelsus (semaglutide, pill)', '3 mg');
	for (let day = -9; day < 0; day++) await doseOn(page, '3', day);
	await page.goto('/level?range=2w');
	const at = await page.getByRole('img', { name: /^Estimated level from/ }).locator('[data-shape]').evaluateAll((all) =>
		all.map((e) => Number(/translate\(([\d.]+)/.exec(e.getAttribute('transform') ?? '')?.[1]))
	);
	expect(at.length).toBeGreaterThan(1);
	for (let i = 1; i < at.length; i++) expect(at[i] - at[i - 1]).toBeGreaterThanOrEqual(39.8);
});

test('a custom medication without values says what is missing', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/medications/new');
	await page.getByRole('radio', { name: 'Something else' }).check();
	await page.getByLabel('Name', { exact: true }).fill('Unknown pen');
	await page.getByRole('radio', { name: 'Injection', exact: true }).check();
	await page.getByRole('radio', { name: 'mg' }).check();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/medications');
	await doseOn(page, '1', -1);
	await hydrated(page, '/level');
	await expect(page.getByText('Unknown pen: add a half-life and a time to peak to see an estimate', { exact: true })).toBeVisible();
	await page.getByRole('link', { name: 'Edit Unknown pen' }).click();
	const sheet = page.getByRole('dialog', { name: 'Edit medication' });
	await sheet.getByLabel('Half-life, in hours').fill('24');
	await sheet.getByLabel('Time to peak, in hours').fill('6');
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByText(/^Unknown pen: about [\d.]+ mg$/)).toBeVisible();
	await expect(
		page.getByText('Estimated from the doses you logged and the half-life and time to peak you entered.')
	).toBeVisible();
	await page.getByText('How this is worked out').click();
	await expect(page.getByText('Your own values.')).toBeVisible();
});

test('a schedule adds the planned part', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -1);
	await page.goto('/medications');
	await page.getByRole('link', { name: 'Set a schedule Ozempic' }).click();
	await page.getByLabel('Starting').fill(madridDate(-1));
	await page.getByLabel('At', { exact: true }).fill('09:00');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/medications');
	await page.goto('/level');
	await expect(page.getByRole('heading', { name: 'Planned' })).toBeVisible();
	await expect(page.locator('#level-summary').getByText(/about [\d.]+ mg if you take 0\.25 mg on time$/)).toBeVisible();
});

test('the dates under the chart are days in the person’s time zone, and "Planned" stays in the chart', async ({
	browser,
	page
}) => {
	// The one of the two zones whose date is not that of UTC now.
	const zone = new Date().getUTCHours() >= 11 ? 'Pacific/Kiritimati' : 'Pacific/Pago_Pago';
	const day = (ms: number) =>
		new Intl.DateTimeFormat('en-GB', { timeZone: zone, day: 'numeric', month: 'short' }).format(ms);
	await signInMember(page, await createMember(browser));
	await welcome(page, zone);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await hydrated(page, '/doses/new');
	await page.getByLabel('Amount').fill('0.25');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/timeline');
	await page.goto('/level?range=2w');
	const ticks = page.getByRole('img', { name: /^Estimated level from/ }).locator('[data-tick]');
	await expect(ticks.last()).toHaveText(day(Date.now()));
	await page.goto('/');
	await expect(page.getByRole('img', { name: 'Estimated level over the last interval', exact: true }).locator('[data-tick]').last()).toHaveText(day(Date.now()));

	await page.goto('/medications');
	await page.getByRole('link', { name: 'Set a schedule Ozempic' }).click();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/medications');
	for (const range of ['2w', '6m']) {
		await page.goto(`/level?range=${range}`);
		const chart = page.getByRole('img', { name: /^Estimated level from/ });
		const right = await chart.locator('text', { hasText: 'Planned' }).evaluate((e) => {
			const b = (e as SVGTextElement).getBBox();
			return b.x + b.width;
		});
		expect(right, range).toBeLessThanOrEqual(320);
	}
	await expect(page.getByText('Chart data')).toBeVisible();
	await page.getByText('Chart data').click();
	const cells = page.getByRole('region', { name: 'Chart data' }).getByRole('cell');
	await expect(cells.nth(2)).toHaveText(/^\d+ \w{3,4}$/);
});

test('the ranges keep the page', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -1);
	await page.goto('/level');
	for (const name of ['2 weeks', '1 month', '3 months', '6 months', 'All']) {
		await page.getByRole('navigation', { name: 'Range' }).getByRole('link', { name }).click();
		await expect(page.getByRole('navigation', { name: 'Range' }).getByRole('link', { name })).toHaveAttribute(
			'aria-current',
			'page'
		);
		await expect(page.getByText(/^Ozempic: about [\d.]+ mg$/)).toBeVisible();
	}
});

test('Home shows the estimated level now', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -1);
	await page.goto('/');
	const card = page.getByRole('heading', { level: 2, name: 'Estimated level now' }).locator('xpath=../..');
	await expect(card.getByText(/^Ozempic: about [\d.]+ mg$/)).toBeVisible();
	await expect(card.getByText(DISCLAIMER)).toBeVisible();
	await expect(card.getByRole('link', { name: 'Estimated level' })).toBeVisible();
});

test('two medications of one name draw without a key clash, and the axis never goes below zero', async ({
	browser,
	page
}) => {
	await freshMember(browser, page);
	const errors: string[] = [];
	page.on('pageerror', (err) => errors.push(err.message));
	const addPen = async () => {
		await page.goto('/medications/new');
		await page.getByRole('radio', { name: 'Something else' }).check();
		await page.getByLabel('Name', { exact: true }).fill('My pen');
		await page.getByRole('radio', { name: 'Injection', exact: true }).check();
		await page.getByRole('radio', { name: 'mg' }).check();
		await page.getByLabel('Half-life, in hours').fill('24');
		await page.getByLabel('Time to peak, in hours').fill('6');
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page).toHaveURL('/medications');
	};
	await addPen();
	await doseOn(page, '0.25', -2);
	await page.goto('/medications');
	await page.getByRole('link', { name: 'Edit My pen' }).click();
	await page.getByText('Archive this medication').click();
	await page.getByRole('button', { name: 'Archive' }).click();
	await expect(page.getByText('Medication archived')).toBeVisible();
	await addPen();
	await doseOn(page, '0.5', -1);
	for (const path of ['/level', '/']) {
		await page.goto(path);
		await page.waitForLoadState('networkidle');
		await expect(page.getByText(/^My pen: about [\d.]+ mg$/)).toBeVisible();
		await expect(page.getByText(/^My pen \(archived\): about [\d.]+ mg$/)).toBeVisible();
		const ticks = await page.locator('[data-tick]').allTextContents();
		expect(ticks.length).toBeGreaterThan(0);
		expect(ticks.filter((t) => t.trimStart().startsWith('-') || t.trimStart().startsWith('−'))).toEqual([]);
	}
	expect(errors).toEqual([]);
});

/** Logs one built-in effect on its own page, days from today at the time given. */
async function effectOn(page: Page, name: string, days: number, time: string) {
	await hydrated(page, '/side-effects/new');
	await page.getByRole('checkbox', { name, exact: true }).check();
	await page.getByLabel('Date').fill(madridDate(days));
	await page.getByLabel('Time').fill(time);
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/side-effects');
}

test('Show side effects marks them on the curve and counts them by third', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -3);
	await effectOn(page, 'Nausea', -2, '10:00');
	await hydrated(page, '/level');
	await expect(page.locator('[data-marker]')).toHaveCount(0);
	await page.getByRole('checkbox', { name: 'Show side effects' }).check();
	await expect(page).toHaveURL(/effects=1/);
	await expect(page.getByRole('img', { name: /^Estimated level from/ }).locator('[data-marker]')).toHaveCount(1);
	await expect(page.getByRole('list', { name: 'Legend' }).getByText('Side effect')).toBeVisible();
	const list = page.getByRole('heading', { name: 'Side effects in this range' }).locator('xpath=../..');
	await expect(list.getByText(/Nausea · 1 day after a dose of Ozempic$/)).toBeVisible();
	const thirds = page.getByRole('heading', { name: 'When in the dosing interval' }).locator('xpath=../..');
	await expect(thirds.getByText('Nausea early 1 · middle 0 · late 0', { exact: true })).toBeVisible();
	await expect(thirds.getByRole('table')).toHaveCount(0);
	await expect(page.getByRole('checkbox', { name: 'Show side effects' })).toBeChecked();
	await expect(page.getByRole('navigation', { name: 'Range' }).getByRole('link', { name: '3 months' })).toHaveAttribute(
		'href',
		/effects=1/
	);
	await page.getByRole('navigation', { name: 'Range' }).getByRole('link', { name: '3 months' }).click();
	await expect(page.getByText(/Nausea · 1 day after a dose of Ozempic$/)).toBeVisible();
	expect(await page.getByText('caused by').count()).toBe(0);
});

test('side effects on with none in range', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -3);
	await page.goto('/level?effects=1');
	await expect(page.getByText('No side effects in this range.')).toBeVisible();
	await expect(page.getByRole('heading', { name: 'When in the dosing interval' })).toHaveCount(0);
	await expect(page.locator('[data-marker]')).toHaveCount(0);
});

test('a custom medication without a schedule has no interval table', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/medications/new');
	await page.getByRole('radio', { name: 'Something else' }).check();
	await page.getByLabel('Name', { exact: true }).fill('My pen');
	await page.getByRole('radio', { name: 'Injection', exact: true }).check();
	await page.getByRole('radio', { name: 'mg' }).check();
	await page.getByLabel('Half-life, in hours').fill('24');
	await page.getByLabel('Time to peak, in hours').fill('6');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/medications');
	await doseOn(page, '1', -3);
	await effectOn(page, 'Fatigue', -2, '10:00');
	await page.goto('/level?effects=1');
	await expect(page.locator('[data-marker]')).toHaveCount(1);
	await expect(page.getByText(/Fatigue · 1 day after a dose of My pen$/)).toBeVisible();
	await expect(page.getByRole('heading', { name: 'When in the dosing interval' })).toHaveCount(0);
});

test('See them on the estimated level lands on the level page with the switch on', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -3);
	await effectOn(page, 'Nausea', -2, '10:00');
	await page.getByRole('link', { name: 'See them on the estimated level' }).click();
	await expect(page).toHaveURL(/\/level\?range=1m&effects=1/);
	await expect(page.getByRole('checkbox', { name: 'Show side effects' })).toBeChecked();
	await expect(page.locator('[data-marker]')).toHaveCount(1);
});
