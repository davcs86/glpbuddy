import AxeBuilder from '@axe-core/playwright';
import { expect, test, type BrowserContext, type Page } from '@playwright/test';
import { clock, when } from '@hom3lab/tenant-kit-ui/dates';
import { addMedication, freshMember, hydrated, madridDay } from './glp-setup';

async function axeClean(page: Page) {
	for (const width of [390, 1280]) {
		await page.setViewportSize({ width, height: 844 });
		expect((await new AxeBuilder({ page }).analyze()).violations, `axe at ${width} px`).toEqual([]);
	}
}

const latest = (page: Page) => page.getByRole('heading', { level: 2, name: 'Latest entries' }).locator('xpath=../..');

test('a dose logged at the suggested site moves the next suggestion', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await hydrated(page, '/');
	await expect(page.getByText('Abdomen, upper left · not used yet')).toBeVisible();
	await page.getByRole('link', { name: 'Log dose' }).click();
	const sheet = page.getByRole('dialog', { name: 'Log dose' });
	await expect(sheet).toBeVisible();
	await expect(sheet.getByLabel('Amount')).toHaveValue('0.25');
	const next = 'Abdomen, upper left, not used yet, Next';
	await expect(sheet.getByRole('button', { name: next })).toHaveAttribute('aria-pressed', 'true');
	await sheet.getByText('All sites as a list').click();
	await expect(sheet.getByRole('radio', { name: next })).toBeChecked();
	await axeClean(page);
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByText('Dose logged')).toBeVisible();
	await expect(page.getByText('Abdomen, upper right · not used yet')).toBeVisible();
	await expect(latest(page).getByRole('link', { name: /Dose · Ozempic 0\.25 mg · Abdomen, upper left/ })).toBeVisible();

	// Another site chosen on the map: the next suggestion skips it.
	await page.getByRole('link', { name: 'Log dose' }).click();
	await expect(sheet.getByRole('button', { name: 'Abdomen, upper right, not used yet, Next' })).toBeVisible();
	await sheet.getByRole('button', { name: 'Left thigh, not used yet' }).click();
	await sheet.getByText('All sites as a list').click();
	await expect(sheet.getByRole('radio', { name: 'Left thigh, not used yet' })).toBeChecked();
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByText('Abdomen, upper right · not used yet')).toBeVisible();
	await page.goto('/sites');
	await expect(page.getByText('Next: Abdomen, upper right')).toBeVisible();
});

test('the form names its medication and the site chosen, and the list of sites is folded', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await page.setViewportSize({ width: 390, height: 844 });
	await hydrated(page, '/');
	await page.getByRole('link', { name: 'Log dose' }).click();
	const sheet = page.getByRole('dialog', { name: 'Log dose' });
	await expect(sheet.getByText('Ozempic · injection')).toBeVisible();
	const choice = sheet.locator('[data-choice]');
	await expect(choice).toHaveText('Abdomen, upper left · not used yet · Next');
	const sites = sheet.getByRole('button', { name: /used/ });
	await expect(sites).toHaveCount(8);
	await expect(sheet.getByRole('radio')).toHaveCount(0);

	// No two circles are closer than 52 px, the word "Next" lies on none of them, and the drawing is centred.
	const boxOf = async (l: ReturnType<Page['locator']>) => (await l.boundingBox()) ?? { x: 0, y: 0, width: 0, height: 0 };
	const boxes = await Promise.all((await sites.all()).map(boxOf));
	for (const [i, a] of boxes.entries()) {
		expect(a.width).toBe(44);
		for (const b of boxes.slice(i + 1)) expect(Math.hypot(a.x - b.x, a.y - b.y)).toBeGreaterThanOrEqual(51.9);
	}
	const word = await boxOf(sheet.getByText('Next', { exact: true }));
	for (const b of boxes)
		expect(
			word.x + word.width <= b.x || b.x + b.width <= word.x || word.y + word.height <= b.y || b.y + b.height <= word.y
		).toBe(true);
	const middle = boxes.reduce((sum, b) => sum + b.x + b.width / 2, 0) / boxes.length;
	const field = await boxOf(sheet.getByLabel('Note'));
	expect(Math.abs(middle - field.x - field.width / 2)).toBeLessThan(1);

	await sheet.getByRole('button', { name: 'Right thigh, not used yet' }).click();
	await expect(choice).toHaveText('Right thigh · not used yet');
	await sheet.getByRole('button', { name: 'Not sure', exact: true }).click();
	await expect(choice).toHaveText('Not sure');
	await sheet.getByText('All sites as a list').click();
	await sheet.getByRole('radio', { name: 'Left thigh, not used yet' }).check();
	await expect(choice).toHaveText('Left thigh · not used yet');
	await expect(sheet.getByRole('button', { name: 'Left thigh, not used yet' })).toHaveAttribute('aria-pressed', 'true');
	await sheet.getByText('All sites as a list').click();
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet).toBeHidden();
	await expect(latest(page).getByRole('link', { name: /Ozempic 0\.25 mg · Left thigh/ })).toBeVisible();
});

test('at 200 % text no two site circles touch, and the word "Next" lies on none', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	const circles = async (path: string, width: number, next: string) => {
		await page.setViewportSize({ width, height: 844 });
		await hydrated(page, path);
		await page.evaluate(() => (document.documentElement.style.fontSize = '200%'));
		const found = await page.locator('[data-site]').evaluateAll((all) => {
			const word = [...document.querySelectorAll('[data-site] span')].map((e) => e.getBoundingClientRect())[0];
			const boxes = all.map((e) => ({ site: (e as HTMLElement).dataset.site, box: e.getBoundingClientRect() }));
			return {
				count: boxes.length,
				small: boxes.filter(({ box }) => box.width < 43.99 || box.height < 43.99).map((b) => b.site),
				touching: boxes.flatMap((a, i) =>
					boxes
						.slice(i + 1)
						.filter((b) => Math.hypot(a.box.x - b.box.x, a.box.y - b.box.y) < (a.box.width + b.box.width) / 2)
						.map((b) => `${a.site} ${b.site}`)
				),
				covered: boxes
					.filter(({ box: b }) => word.right > b.left && word.left < b.right && word.bottom > b.top && word.top < b.bottom)
					.map((b) => b.site),
				next: all.filter((e) => e.textContent?.trim() === 'Next').map((e) => (e as HTMLElement).dataset.site)
			};
		});
		expect.soft(found, `${path} at ${width} px`).toEqual({ count: 8, small: [], touching: [], covered: [], next: [next] });
	};
	for (const width of [390, 320]) for (const path of ['/doses/new', '/sites']) await circles(path, width, 'abdomen_upper_left');
	// Next on the belly's lower row, whose word is beside the circle.
	await page.getByRole('checkbox', { name: /^Abdomen, upper/ }).first().uncheck();
	await page.getByRole('checkbox', { name: /^Abdomen, upper/ }).last().uncheck();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByText('Saved')).toBeVisible();
	for (const width of [390, 320]) await circles('/sites', width, 'abdomen_lower_left');
});

test('a dose is edited and deleted from the timeline', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await hydrated(page, '/doses/new');
	await page.getByLabel('Note').fill('after breakfast');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/timeline');
	await hydrated(page, '/timeline');
	await axeClean(page);
	await page.getByRole('link', { name: /Dose · Ozempic 0\.25 mg/ }).click();
	const sheet = page.getByRole('dialog', { name: 'Edit dose' });
	await expect(sheet.getByLabel('Note')).toHaveValue('after breakfast');
	await sheet.getByLabel('Amount').fill('0.5');
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByText('Dose saved')).toBeVisible();
	await page.getByRole('link', { name: /Dose · Ozempic 0\.5 mg/ }).click();
	await sheet.getByText('Delete this dose', { exact: true }).click();
	await sheet.getByRole('button', { name: 'Yes, delete this dose' }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByText('Dose deleted')).toBeVisible();
	await expect(page.getByText('Nothing logged yet')).toBeVisible();
});

test('"Not sure" saves a dose with no site and leaves the suggestion where it was', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await hydrated(page, '/');
	await page.getByRole('link', { name: 'Log dose' }).click();
	const sheet = page.getByRole('dialog', { name: 'Log dose' });
	await sheet.getByText('All sites as a list').click();
	await expect(sheet.getByRole('radio', { name: 'Abdomen, upper left, not used yet, Next' })).toBeChecked();
	await sheet.getByRole('button', { name: 'Not sure', exact: true }).click();
	await expect(sheet.getByRole('radio', { name: 'Not sure', exact: true })).toBeChecked();
	await expect(sheet.getByRole('button', { name: 'Not sure', exact: true })).toHaveAttribute('aria-pressed', 'true');
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByText('Abdomen, upper left · not used yet')).toBeVisible();
	const row = latest(page).getByRole('link', { name: /Dose · Ozempic 0\.25 mg/ });
	await expect(row).toBeVisible();
	await expect(row).not.toContainText(' · Abdomen');
	await row.click();
	const edit = page.getByRole('dialog', { name: 'Edit dose' });
	await edit.getByText('All sites as a list').click();
	await expect(edit.getByRole('radio', { name: 'Not sure', exact: true })).toBeChecked();
});

test('switching to a medication with no amount to prefill empties the amount', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await page.goto('/medications/new');
	await page.getByRole('radio', { name: 'Something else' }).check();
	await page.getByLabel('Name', { exact: true }).fill('My compound');
	await page.getByRole('radio', { name: 'units' }).check();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/medications');
	await hydrated(page, '/doses/new');
	await page.getByRole('radio', { name: 'Ozempic' }).check();
	await expect(page.getByLabel('Amount')).toHaveValue('0.25');
	await page.getByRole('radio', { name: 'My compound' }).check();
	await expect(page.getByLabel('Amount')).toHaveValue('');
});

test.describe('without JavaScript', () => {
	test.use({ javaScriptEnabled: false });

	test('with a pill added first, an injection still gets its site', async ({ browser, page }) => {
		await freshMember(browser, page);
		await addMedication(page, 'Rybelsus (semaglutide, pill)', '3 mg');
		await addMedication(page, 'Ozempic (semaglutide, injection)');
		await hydrated(page, '/doses/new');
		await page.getByRole('radio', { name: 'Ozempic' }).check();
		await page.getByLabel('Amount').fill('0.25');
		await page.getByRole('radio', { name: 'Right thigh, not used yet' }).check();
		await page.getByRole('button', { name: 'Save' }).click();
		// The amount was drawn for the pill, so it is asked about once.
		await expect(page.getByText('Check the amount. It is now for Ozempic, in mg.').first()).toBeVisible();
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page).toHaveURL('/timeline');
		await expect(page.getByRole('link', { name: /Dose · Ozempic 0\.25 mg · Right thigh/ })).toBeVisible();
	});

	test('the dose form is a page: the site is a radio group, a future time is refused, a pill takes no site', async ({
		browser,
		page
	}) => {
		await freshMember(browser, page);
		await addMedication(page, 'Ozempic (semaglutide, injection)');
		await addMedication(page, 'Rybelsus (semaglutide, pill)', '3 mg');
		await hydrated(page, '/doses/new');
		await expect(page.getByRole('heading', { level: 1, name: 'Log dose' })).toBeVisible();
		await expect(page.getByRole('button', { name: /Abdomen/ })).toHaveCount(0);
		await expect(page.getByRole('radio', { name: 'Abdomen, upper left, not used yet, Next' })).toBeChecked();
		await page.getByRole('radio', { name: 'Ozempic' }).check();
		await page.getByLabel('Amount').fill('0.25');
		await page.getByLabel('Date').fill('2099-01-01');
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page.getByText("The time can’t be in the future.").first()).toBeVisible();
		await expect(page.getByLabel('Amount')).toHaveValue('0.25');
		await page.getByLabel('Date').fill('2026-01-02');
		await page.getByRole('radio', { name: 'Right thigh, not used yet' }).check();
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page).toHaveURL('/timeline');
		await page.goto('/timeline?range=custom&from=2026-01-01&to=2026-01-03');
		await expect(page.getByRole('link', { name: /Dose · Ozempic 0\.25 mg · Right thigh/ })).toBeVisible();

		await hydrated(page, '/doses/new');
		await page.getByRole('radio', { name: 'Rybelsus' }).check();
		await page.getByLabel('Amount').fill('3');
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page.getByText('Check the amount. It is now for Rybelsus, in mg.').first()).toBeVisible();
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page).toHaveURL('/timeline');
		await expect(page.getByRole('link', { name: 'Dose · Rybelsus 3 mg', exact: false })).toBeVisible();
		await expect(page.getByRole('link', { name: /Rybelsus 3 mg · / })).toHaveCount(0);
	});
});

test('Home and Log dose say when the last dose was, and how much', async ({ browser, page }) => {
	const zone = 'Europe/Madrid';
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await hydrated(page, '/');
	await expect(page.getByRole('link', { name: 'Log dose Ozempic' })).toBeVisible();
	await expect(page.getByText(/Last dose/)).toHaveCount(0);
	await page.goto('/doses/new');
	await expect(page.getByText(/Last dose/)).toHaveCount(0);

	const log = async (amount: string, days: number, time: string) => {
		await hydrated(page, '/doses/new');
		await page.getByLabel('Amount').fill(amount);
		await page.getByLabel('Date').fill(new Intl.DateTimeFormat('en-CA', { timeZone: zone }).format(madridDay(days)));
		await page.getByLabel('Time').fill(time);
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page).toHaveURL('/timeline');
	};
	const says = async (line: string) => {
		for (const path of ['/', '/doses/new']) {
			await page.goto(path);
			await expect(page.getByText(line, { exact: true }), path).toBeVisible();
		}
	};
	await log('0.25', -10, '09:54');
	const then = when(madridDay(-10), Date.now(), zone).replace(/\d\d:\d\d$/, '09:54');
	await says(`Last dose ${then} · 0.25 mg`);
	await log('0.5', -1, '09:54');
	await says('Last dose yesterday 09:54 · 0.5 mg');
	// An earlier dose added later is not the last one.
	await log('1', -2, '09:54');
	await says('Last dose yesterday 09:54 · 0.5 mg');
	await log('0.75', 0, '00:00');
	await says('Last dose today 00:00 · 0.75 mg');
	await page.goto('/timeline');
	await page.getByRole('link', { name: /Dose · Ozempic 0\.75 mg/ }).click();
	await expect(page.getByRole('heading', { name: 'Edit dose' })).toBeVisible();
	await expect(page.getByText(/Last dose/)).toHaveCount(0);
});

test('the last dose in the form is that of the medication chosen', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await hydrated(page, '/doses/new');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/timeline');
	await addMedication(page, 'Rybelsus (semaglutide, pill)', '3 mg');
	await hydrated(page, '/doses/new');
	await page.getByRole('radio', { name: 'Ozempic' }).check();
	await expect(page.getByText(/^Last dose today \d\d:\d\d · 0\.25 mg$/)).toBeVisible();
	await page.getByRole('radio', { name: 'Rybelsus' }).check();
	await expect(page.getByText(/Last dose/)).toHaveCount(0);
});

/** Logs a dose of the one medication now, on another device of the same person. */
async function logElsewhere(context: BrowserContext) {
	const other = await context.newPage();
	await hydrated(other, '/doses/new');
	await other.getByRole('button', { name: 'Save' }).click();
	await expect(other).toHaveURL('/timeline');
	await other.close();
}

test('a link that was only touched before opens with what is true now', async ({ browser, context, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await hydrated(page, '/');
	const link = page.getByRole('navigation', { name: 'Primary' }).getByRole('link', { name: 'Timeline', exact: true });
	const early = page
		.waitForResponse((r) => new URL(r.url()).pathname === '/timeline/__data.json', { timeout: 1000 })
		.catch(() => null);
	await link.dispatchEvent('touchstart');
	await early;
	await logElsewhere(context);
	await link.click();
	await expect(page).toHaveURL('/timeline');
	await expect(page.getByRole('link', { name: /Dose · Ozempic 0\.25 mg/ })).toBeVisible();
});

test('Log dose opened again has the time and the last dose of now', async ({ browser, context, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await hydrated(page, '/');
	// The first opening, as if it were just after midnight.
	await page.route(
		(url) => url.pathname === '/doses/new/__data.json',
		async (route) => {
			const response = await route.fetch();
			await route.fulfill({ response, body: (await response.text()).replace(/"\d\d:\d\d"/, '"00:01"') });
		},
		{ times: 1 }
	);
	const sheet = page.getByRole('dialog', { name: 'Log dose' });
	await page.getByRole('link', { name: 'Log dose Ozempic' }).click();
	await expect(sheet.getByLabel('Time')).toHaveValue('00:01');
	await expect(sheet.getByText(/Last dose/)).toHaveCount(0);
	await sheet.getByRole('button', { name: 'Cancel' }).click();
	await expect(sheet).toBeHidden();
	await logElsewhere(context);
	const before = Date.now();
	await page.getByRole('link', { name: 'Log dose Ozempic' }).click();
	await expect(sheet.getByText(/^Last dose today \d\d:\d\d · 0\.25 mg$/)).toBeVisible();
	const now = [before, Date.now()].map((ms) => clock(ms, 'Europe/Madrid'));
	expect(now).toContain(await sheet.getByLabel('Time').inputValue());
});
