import { expect, test, type Page } from '@playwright/test';
import { dayLabel } from '@hom3lab/tenant-kit-ui/dates';
import { addMedication, createMember, freshMember, hydrated, madridDay, signInMember, welcome } from './glp-setup';

/** The date days from today in Madrid, the zone freshMember's welcome picks, as a date field holds it. */
function madridDate(days: number) {
	return new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(madridDay(days));
}

/** Adds a weight in kg through the Weight page's sheet, days from today at 08:00. */
async function addWeight(page: Page, kg: string, days: number) {
	await page.getByRole('link', { name: 'Add weight' }).first().click();
	const sheet = page.getByRole('dialog', { name: 'Add weight' });
	await sheet.getByLabel('Weight (kg)').fill(kg);
	await sheet.getByLabel('Date').fill(madridDate(days));
	await sheet.getByLabel('Time').fill('08:00');
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByText('Weight added').last()).toBeVisible();
}

/** Logs a dose of the only (or the named) medication on its own page: now for 0 days, else days from today at 09:00. */
async function doseOn(page: Page, amount: string, days: number, medication?: string) {
	await hydrated(page, '/doses/new');
	if (medication) await page.getByRole('radio', { name: medication }).check();
	await page.getByLabel('Amount').fill(amount);
	if (days < 0) {
		await page.getByLabel('Date').fill(madridDate(days));
		await page.getByLabel('Time').fill('09:00');
	}
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/timeline');
}

/** Saves the profile form and waits for its answer. */
async function save(page: Page) {
	const button = page.getByRole('button', { name: 'Save', exact: true });
	await button.click();
	// The toast of the save before may still stand.
	await expect(button).not.toHaveAttribute('aria-busy', 'true');
	await expect(page.getByText('Profile saved').last()).toBeVisible();
}

const entries = (page: Page) => page.getByRole('heading', { level: 2, name: 'Entries' }).locator('xpath=../..');

test('weights added from the Weight page draw the chart, its table and the change over the range', async ({
	browser,
	page
}) => {
	await freshMember(browser, page);
	await hydrated(page, '/weight');
	await expect(page.getByText('No weight yet')).toBeVisible();
	await addWeight(page, '80.4', -3);
	await expect(page.getByText('Only one weight in this range, so there is no line to draw.')).toBeVisible();
	await addWeight(page, '80', -2);
	await addWeight(page, '79.6', -1);
	await expect(page.getByRole('img', { name: /^Weight from \d+ \w{3}( \d{4})? to \d+ \w{3}\b(?! \d)/ })).toBeVisible();
	await expect(page.getByText('−0.4 kg · −1.4 kg per week')).toBeVisible();
	await expect(page.getByRole('list', { name: 'Legend' }).getByText('7-day trend')).toBeVisible();
	await page.getByText('Chart data').click();
	const table = page.getByRole('table');
	await expect(table.getByRole('columnheader')).toHaveText(['Date', 'Weight, kg', '7-day trend, kg', 'Dose in effect']);
	await expect(table.getByRole('row')).toHaveCount(4);
	await expect(table.getByRole('row').nth(3).getByRole('cell')).toHaveText(['79.6', '80', '—']);
	await expect(entries(page).getByRole('link')).toHaveCount(3);

	await entries(page).getByRole('link', { name: /80\.4 kg$/ }).click();
	const edit = page.getByRole('dialog', { name: 'Edit weight' });
	await expect(edit.getByLabel('Weight (kg)')).toHaveValue('80.4');
	await edit.getByLabel('Weight (kg)').fill('81');
	await edit.getByRole('button', { name: 'Save' }).click();
	await expect(edit).toBeHidden();
	await expect(page.getByText('Weight saved').last()).toBeVisible();
	await expect(entries(page).getByRole('link', { name: /81 kg$/ })).toBeVisible();

	await entries(page).getByRole('link', { name: /81 kg$/ }).click();
	await edit.getByText('Delete this weight', { exact: true }).click();
	await edit.getByRole('button', { name: 'Yes, delete this weight' }).click();
	await expect(edit).toBeHidden();
	await expect(page.getByText('Weight deleted').last()).toBeVisible();
	await expect(entries(page).getByRole('link')).toHaveCount(2);

	await page.getByRole('link', { name: '1 week' }).click();
	await expect(page.getByRole('link', { name: '1 week' })).toHaveAttribute('aria-current', 'page');
	await expect(entries(page).getByRole('link')).toHaveCount(2);
});

test('a goal and a height in Profile give the Goal and BMI rows; st and lb shows stones', async ({ browser, page }) => {
	await freshMember(browser, page);
	await hydrated(page, '/weight');
	await addWeight(page, '80', -1);
	await expect(page.getByText('BMI', { exact: true })).toHaveCount(0);
	await expect(page.getByText(/to your goal of/)).toHaveCount(0);
	await page.goto('/profile');
	await page.getByLabel('Height (cm)').fill('175');
	await page.getByLabel('Goal weight (kg)').fill('75');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByText('Profile saved')).toBeVisible();
	await expect(page.getByLabel('Height (cm)')).toHaveValue('175');
	await page.goto('/weight');
	await expect(page.getByText('5 kg to your goal of 75 kg')).toBeVisible();
	await expect(page.getByText('26.1', { exact: true })).toBeVisible();

	await page.goto('/profile');
	await page.getByRole('radio', { name: 'st and lb' }).check();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByText('Profile saved')).toBeVisible();
	await expect(page.getByLabel('Goal weight (st)')).toHaveValue('11');
	await expect(page.getByLabel('Goal weight (lb)')).toHaveValue('11.35');
	await page.goto('/weight');
	await expect(entries(page).getByRole('link', { name: /12 st 8\.37 lb$/ })).toBeVisible();
	await expect(page.getByText('11 lb to your goal of 11 st 11.35 lb')).toBeVisible();
});

test('a goal that is passed is said to be behind: below it, or above a goal of gaining', async ({ browser, page }) => {
	await freshMember(browser, page);
	await hydrated(page, '/weight');
	await addWeight(page, '80', -5);
	await addWeight(page, '74.6', -1);
	const goal = async (kg: string) => {
		await page.goto('/profile');
		await page.getByLabel('Goal weight (kg)').fill(kg);
		await save(page);
		await page.goto('/weight');
	};
	await goal('75');
	await expect(page.getByText('0.4 kg below your goal of 75 kg', { exact: true })).toBeVisible();
	await goal('74.64');
	await expect(page.getByText('0.04 kg below your goal of 74.64 kg', { exact: true })).toBeVisible();
	await goal('74');
	await expect(page.getByText('0.6 kg to your goal of 74 kg', { exact: true })).toBeVisible();
	await hydrated(page, '/weight');
	await addWeight(page, '85', -4);
	await addWeight(page, '90.5', -1);
	await goal('88');
	await expect(page.getByText('2.5 kg above your goal of 88 kg', { exact: true })).toBeVisible();
});

test('changing units keeps height and goal', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/profile');
	await page.getByLabel('Height (cm)').fill('175');
	await page.getByLabel('Goal weight (kg)').fill('75');
	await page.getByRole('radio', { name: 'ft and in' }).check();
	await page.getByRole('radio', { name: 'lb', exact: true }).check();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByText('Profile saved')).toBeVisible();
	await expect(page.getByLabel('Height (ft)')).toHaveValue('5');
	await expect(page.getByLabel('Height (in)')).toHaveValue('8.9');
	await expect(page.getByLabel('Goal weight (lb)')).toHaveValue('165.35');
	await page.getByLabel('Height (in)').fill('8.91');
	await page.getByLabel('Goal weight (lb)').fill('176.4');
	await save(page);
	await expect(page.getByLabel('Height (in)')).toHaveValue('8.91');
	// Typed now in inches and pounds: shown in cm and kg, saved untouched twice (a unit switch, then a rename), and
	// shown back in inches and pounds exactly as typed. Re-typing 175 cm or 80.01 kg would read 8.9 in and 176.39 lb.
	await page.getByRole('radio', { name: 'cm', exact: true }).check();
	await page.getByRole('radio', { name: 'kg', exact: true }).check();
	await save(page);
	await expect(page.getByLabel('Height (cm)')).toHaveValue('175');
	await expect(page.getByLabel('Goal weight (kg)')).toHaveValue('80.01');
	await page.getByLabel('Display name').fill('Sam R');
	await save(page);
	await page.getByRole('radio', { name: 'ft and in' }).check();
	await page.getByRole('radio', { name: 'lb', exact: true }).check();
	await save(page);
	await expect(page.getByLabel('Height (in)')).toHaveValue('8.91');
	await expect(page.getByLabel('Goal weight (lb)')).toHaveValue('176.4');
});

test('a note-only edit keeps a weight typed in pounds exactly as typed', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/profile');
	await page.getByRole('radio', { name: 'lb', exact: true }).check();
	await save(page);
	await hydrated(page, '/weight/new');
	await page.getByLabel('Weight (lb)').fill('176.4');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/weight');
	const href = (await entries(page).getByRole('link', { name: /176\.4 lb$/ }).getAttribute('href')) ?? '';
	await page.goto('/profile');
	await page.getByRole('radio', { name: 'kg', exact: true }).check();
	await save(page);
	await page.goto(href);
	await expect(page.getByLabel('Weight (kg)')).toHaveValue('80.01');
	await page.getByLabel('Note').fill('after breakfast');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/weight');
	await page.goto('/profile');
	await page.getByRole('radio', { name: 'lb', exact: true }).check();
	await save(page);
	await page.goto(href);
	await expect(page.getByLabel('Weight (lb)')).toHaveValue('176.4');
	await expect(page.getByLabel('Note')).toHaveValue('after breakfast');
});

/** How the chart's dose labels lie to each other, to their lines and to the numbers of the axes. */
async function doseLabels(page: Page) {
	const chart = page.getByRole('img', { name: /^Weight from/ });
	return chart.evaluate((node) => {
		const svg = node as SVGSVGElement;
		const box = (e: Element) => (e as SVGGraphicsElement).getBBox();
		const labels = [...svg.querySelectorAll('[data-dose]')].map(box);
		const lines = [...svg.querySelectorAll('line')]
			.map((l) => ({ x: l.x1.baseVal.value, x2: l.x2.baseVal.value, top: l.y1.baseVal.value, bottom: l.y2.baseVal.value }))
			.filter((l) => l.x === l.x2);
		const apart = (a: DOMRect, b: DOMRect) => a.x + a.width <= b.x || b.x + b.width <= a.x || a.y + a.height <= b.y || b.y + b.height <= a.y;
		return {
			apart: labels.every((a, i) => labels.every((b, j) => i === j || apart(a, b))),
			offAxis: [...svg.querySelectorAll('[data-tick]')].map(box).every((t) => labels.every((l) => apart(l, t))),
			lines: lines.length,
			atLine: labels.every((l, i) => Math.min(Math.abs(l.x - 3 - lines[i].x), Math.abs(l.x + l.width + 3 - lines[i].x)) < 1),
			clear: labels.every((l) => !lines.some((v) => v.x > l.x && v.x < l.x + l.width && v.top < l.y + l.height && v.bottom > l.y)),
			inside: labels.every((l) => l.x >= svg.viewBox.baseVal.x && l.x + l.width <= svg.viewBox.baseVal.x + svg.viewBox.baseVal.width)
		};
	});
}

test('every dose change has its label, beside its line and touching no other; the goal keeps clear of the weights', async ({
	browser,
	page
}) => {
	test.setTimeout(60_000);
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	// Three within a week, then three on the last days, the last one after the last weight.
	const doses = [['0.25', -20], ['0.5', -17], ['1', -14], ['1.7', -2], ['2', -1], ['2.4', 0]] as const;
	for (const [amount, day] of doses) await doseOn(page, amount, day);
	await hydrated(page, '/weight');
	for (const [kg, day] of [['84', -25], ['83.4', -15], ['82.6', -8], ['82.2', -1]] as const) await addWeight(page, kg, day);
	await page.goto('/profile');
	await page.getByLabel('Goal weight (kg)').fill('82');
	await save(page);
	await page.setViewportSize({ width: 390, height: 844 });
	await hydrated(page, '/weight');

	await expect(page.locator('svg [data-dose]')).toHaveText(doses.map(([amount]) => `${amount} mg`));
	const goal = await page.getByRole('img', { name: /^Weight from/ }).evaluate((node) => {
		const svg = node as SVGSVGElement;
		const box = (e: Element) => (e as SVGGraphicsElement).getBBox();
		const goal = box(svg.querySelector('[data-goal]') as Element);
		const backing = box((svg.querySelector('[data-goal]') as Element).previousElementSibling as Element);
		const trend = svg.querySelector('polyline') as SVGPolylineElement;
		const crossed = Array.from({ length: 200 }, (_, i) => trend.getPointAtLength((trend.getTotalLength() * i) / 199)).some(
			(p) => p.x >= goal.x && p.x <= goal.x + goal.width && p.y >= goal.y && p.y <= goal.y + goal.height
		);
		return {
			inside: goal.x >= 0 && goal.x + goal.width <= 320,
			backed: backing.x <= goal.x && backing.x + backing.width >= goal.x + goal.width,
			crossed
		};
	});
	expect(await doseLabels(page)).toEqual({ apart: true, offAxis: true, lines: 6, atLine: true, clear: true, inside: true });
	expect(goal).toEqual({ inside: true, backed: true, crossed: false });

	// The table is the chart's numbers as text: all of it stands on a phone, a line to a row.
	await page.getByText('Chart data').click();
	const table = page.getByRole('region', { name: 'Chart data' });
	expect(await table.evaluate((e) => e.scrollWidth - e.clientWidth)).toBe(0);
	const heights = await table.locator('tbody tr').evaluateAll((rows) => rows.map((e) => e.getBoundingClientRect().height));
	expect(Math.max(...heights)).toBeLessThan(50);
});

test('long dose labels keep clear of their lines and of the axis when the first change is at the left edge', async ({
	browser,
	page
}) => {
	test.setTimeout(60_000);
	await freshMember(browser, page);
	await page.goto('/medications/new');
	await page.getByRole('radio', { name: 'Something else' }).check();
	await page.getByLabel('Name', { exact: true }).fill('My compound');
	await page.getByRole('radio', { name: 'units' }).check();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/medications');
	// A step a month: every label is wider than the room to the next line, so all of them run left.
	const doses = [['100', -150], ['110', -120], ['120', -90], ['130', -60], ['140', -30], ['150', 0]] as const;
	for (const [amount, day] of doses) await doseOn(page, amount, day);
	await hydrated(page, '/weight');
	for (const [kg, day] of [['89', -150], ['86', -75], ['82', -1]] as const) await addWeight(page, kg, day);
	await page.getByRole('link', { name: 'All', exact: true }).click();
	await expect(page.locator('svg [data-dose]')).toHaveText(doses.map(([amount]) => `${amount} units`));
	expect(await doseLabels(page)).toEqual({ apart: true, offAxis: true, lines: 6, atLine: true, clear: true, inside: true });
});

test('the chart is coloured by the dose in effect, and two medications offer a choice', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -6);
	await doseOn(page, '0.5', -3);
	await hydrated(page, '/weight');
	await addWeight(page, '82', -5);
	await addWeight(page, '81.5', -2);
	await addWeight(page, '81', -1);
	const legend = page.getByRole('list', { name: 'Legend' });
	await expect(legend.getByText('0.25 mg', { exact: true })).toBeVisible();
	await expect(legend.getByText('0.5 mg', { exact: true })).toBeVisible();
	await expect(page.getByRole('img', { name: /coloured by the dose of Ozempic/ })).toBeVisible();
	await expect(page.locator('svg [data-dose]')).toHaveText(['0.25 mg', '0.5 mg']);
	await expect(page.getByLabel('Colour by dose of')).toHaveCount(0);

	await addMedication(page, 'Mounjaro (tirzepatide, injection)', '2.5 mg');
	await doseOn(page, '2.5', -4, 'Mounjaro');
	await hydrated(page, '/weight');
	await expect(page.getByLabel('Colour by dose of')).toHaveValue(/.+/);
	await page.getByLabel('Colour by dose of').selectOption({ label: 'Mounjaro' });
	await expect(page.getByRole('img', { name: /coloured by the dose of Mounjaro/ })).toBeVisible();
	await expect(legend.getByText('2.5 mg', { exact: true })).toBeVisible();
	await expect(legend.getByText('Before the first dose')).toBeVisible();
});

test("Home's Weight row and the timeline's weight entries", async ({ browser, page }) => {
	await freshMember(browser, page);
	await hydrated(page, '/');
	const row = page.getByRole('heading', { level: 2, name: 'Weight' }).locator('xpath=../..');
	await expect(row.getByText('No weight yet')).toBeVisible();
	await addWeight(page, '80.4', -3);
	await expect(row.getByText(`80.4 kg · ${dayLabel(madridDay(-3), Date.now(), 'Europe/Madrid')}`, { exact: true })).toBeVisible();
	await addWeight(page, '79.6', -1);
	await expect(row.getByText('−0.8 kg since you started · −0.8 kg in the last 30 days')).toBeVisible();

	await hydrated(page, '/timeline');
	await expect(page.getByRole('link', { name: /Weight · 79\.6 kg/ })).toBeVisible();
	await page.getByRole('checkbox', { name: 'Weight' }).uncheck();
	await expect(page.getByRole('link', { name: /Weight · / })).toHaveCount(0);
	await expect(page.getByText('Nothing in this range')).toBeVisible();
	await page.getByRole('link', { name: 'Last 7 days' }).click();
	await expect(page.getByRole('checkbox', { name: 'Weight' })).not.toBeChecked();
});

test('a time a spring-forward skips is kept on its own day, just after the change', async ({ browser, page }) => {
	await signInMember(page, await createMember(browser));
	await welcome(page, 'America/Santiago');
	// Santiago's clocks went from 00:00 to 01:00 on 6 September 2026: 00:30 that day is 01:30, not 23:30 the day before.
	await hydrated(page, '/weight/new');
	await page.getByLabel('Weight (kg)').fill('80');
	await page.getByLabel('Date').fill('2026-09-06');
	await page.getByLabel('Time').fill('00:30');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/weight');
	await page.goto('/weight?range=start');
	const entry = entries(page).getByRole('link', { name: /80 kg$/ });
	await page.goto((await entry.getAttribute('href')) ?? '');
	await expect(page.getByLabel('Date')).toHaveValue('2026-09-06');
	await expect(page.getByLabel('Time')).toHaveValue('01:30');
});

test.describe('without JavaScript', () => {
	test.use({ javaScriptEnabled: false });
	test('the weight form is its own page and refuses an empty weight', async ({ browser, page }) => {
		await freshMember(browser, page);
		await hydrated(page, '/weight/new');
		await expect(page.getByRole('heading', { level: 1, name: 'Add weight' })).toBeVisible();
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page.getByText('Enter a weight from 20 to 500 kg').first()).toBeVisible();
		await page.getByLabel('Weight (kg)').fill('80');
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page).toHaveURL('/weight');
		await expect(entries(page).getByRole('link', { name: /80 kg$/ })).toBeVisible();
	});
});

// The text of the charts is drawn 11 units high at the ticks and 12 elsewhere (COMPONENTS §12), in a drawing that
// shrinks with its card. Where the card has less room than the drawing, the drawing takes the card's side padding too.

/** The widths and root text sizes at which a card can be too narrow; keeps: the design's sizes are reached there. */
const CASES = [
	{ width: 390, text: '100%', keeps: true },
	{ width: 390, text: '200%', keeps: true },
	{ width: 360, text: '100%', keeps: true },
	{ width: 360, text: '200%', keeps: false },
	{ width: 320, text: '100%', keeps: false },
	{ width: 320, text: '200%', keeps: false },
	{ width: 768, text: '200%', keeps: false }
];

test('the text of a chart is as large on a phone as the design has it, and stays off the edge of the card', async ({
	browser,
	page
}) => {
	test.setTimeout(90_000);
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	for (const [amount, day] of [['0.25', -20], ['0.5', -13], ['1', -1]] as const) await doseOn(page, amount, day);
	await hydrated(page, '/weight');
	for (const [kg, day] of [['104.5', -25], ['98', -12], ['91', -1]] as const) await addWeight(page, kg, day);
	await page.goto('/profile');
	await page.getByLabel('Goal weight (kg)').fill('88');
	await save(page);
	await page.goto('/medications');
	await page.getByRole('link', { name: 'Set a schedule Ozempic' }).click();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/medications');

	// The server draws the charts, so they are measured as they stand without JavaScript.
	const storageState = await page.context().storageState();
	const plain = await (await browser.newContext({ storageState, javaScriptEnabled: false })).newPage();
	for (const path of ['/', '/level', '/weight']) {
		for (const { width, text, keeps } of CASES) {
			const where = `${path} at ${width} px, text ${text}`;
			await plain.setViewportSize({ width, height: 844 });
			await plain.goto(path);
			const chart = plain.locator('svg[role=img]').filter({ has: plain.locator('[data-tick]') });
			const drawn = await chart.evaluate(async (node, size) => {
				document.documentElement.style.fontSize = size;
				await document.fonts.ready;
				const svg = node as SVGSVGElement;
				const scale = svg.getScreenCTM()!.a;
				const card = svg.closest('[data-slot=card-content]')!.getBoundingClientRect();
				return [...svg.querySelectorAll('text')].map((t) => {
					const box = t.getBoundingClientRect();
					return {
						tick: t.hasAttribute('data-tick'),
						size: parseFloat(getComputedStyle(t).fontSize) * scale,
						edge: Math.min(box.left - card.left, card.right - box.right)
					};
				});
			}, text);
			const least = (ticks: boolean) => Math.min(...drawn.filter((t) => t.tick === ticks).map((t) => t.size));
			expect(drawn.some((t) => !t.tick), where).toBe(true);
			expect.soft(Math.min(...drawn.map((t) => t.edge)), `${where}: from the edge`).toBeGreaterThanOrEqual(4);
			if (!keeps) continue;
			expect.soft(least(true), `${where}: ticks`).toBeGreaterThanOrEqual(11);
			expect.soft(least(false), `${where}: other text`).toBeGreaterThanOrEqual(12);
		}
	}
});
