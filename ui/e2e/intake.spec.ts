import { expect, test, type Page } from '@playwright/test';
import { createMember, freshMember, hydrated, signInMember, welcome } from './glp-setup';

const SENTENCE = 'Type the numbers from wherever you track food. glpbuddy has no food list.';

/** The card under a level-2 heading. */
const card = (page: Page, heading: string) =>
	page.getByRole('heading', { level: 2, name: heading, exact: true }).locator('xpath=../..');

/** Today's date as the Day column shows it in Madrid, the zone freshMember's welcome picks. */
const madridToday = () =>
	new Intl.DateTimeFormat('en-GB', { timeZone: 'Europe/Madrid', day: 'numeric', month: 'short' }).format(Date.now());

/** Saves the profile form and waits for its answer. */
async function save(page: Page) {
	const button = page.getByRole('button', { name: 'Save', exact: true });
	await button.click();
	// The toast of the save before may still stand.
	await expect(button).not.toHaveAttribute('aria-busy', 'true');
	await expect(page.getByText('Profile saved').last()).toBeVisible();
}

test('the Today block adds each kind and shows totals without targets', async ({ browser, page }) => {
	await freshMember(browser, page);
	await hydrated(page, '/intake');
	await expect(page.getByRole('heading', { level: 1, name: 'Intake' })).toBeVisible();
	const today = card(page, 'Today');
	await expect(today.getByText('Protein 0 g', { exact: true })).toBeVisible();
	await expect(today.getByText('Calories 0 kcal', { exact: true })).toBeVisible();
	await expect(today.getByText('Water 0 ml', { exact: true })).toBeVisible();
	await expect(page.getByText('Nothing logged today.')).toBeVisible();

	await page.getByRole('link', { name: 'Add protein' }).click();
	const sheet = page.getByRole('dialog', { name: 'Add protein' });
	await expect(sheet.getByText(SENTENCE)).toBeVisible();
	await sheet.getByLabel('Amount (g)').fill('30');
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByText('Protein added').last()).toBeVisible();
	await expect(today.getByText('Protein 30 g', { exact: true })).toBeVisible();
	await expect(card(page, 'Entries today').getByRole('link', { name: /Protein 30 g$/ })).toBeVisible();

	await page.getByRole('link', { name: 'Add calories' }).click();
	const calories = page.getByRole('dialog', { name: 'Add calories' });
	await calories.getByLabel('Amount (kcal)').fill('450');
	await calories.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByText('Calories added').last()).toBeVisible();
	await expect(today.getByText('Calories 450 kcal', { exact: true })).toBeVisible();

	await page.getByRole('link', { name: 'Add water' }).click();
	const water = page.getByRole('dialog', { name: 'Add water' });
	await water.getByLabel('Amount (ml)').fill('300');
	await water.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByText('Water added').last()).toBeVisible();
	await expect(today.getByText('Water 300 ml', { exact: true })).toBeVisible();
});

test('targets set in Profile read "of" on the Intake page', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/profile');
	await page.getByLabel('Protein (g)').fill('120');
	await page.getByLabel('Calories (kcal)').fill('1800');
	await page.getByLabel('Water (ml)').fill('2000');
	await save(page);
	await page.goto('/intake');
	const today = card(page, 'Today');
	await expect(today.getByText('Protein 0 of 120 g', { exact: true })).toBeVisible();
	await expect(today.getByText('Calories 0 of 1800 kcal', { exact: true })).toBeVisible();
	await expect(today.getByText('Water 0 of 2000 ml', { exact: true })).toBeVisible();
	const rows = page.getByRole('region', { name: 'Last 7 days' }).getByRole('row');
	await expect(rows).toHaveCount(8);
	await expect(rows.nth(0).getByRole('columnheader')).toHaveText([
		'Day',
		'Protein, of 120 g',
		'Calories, of 1800 kcal',
		'Water, of 2000 ml'
	]);
	await expect(rows.nth(1).getByRole('rowheader')).toHaveText(madridToday());
	await expect(rows.nth(1).getByRole('cell')).toHaveText(['0', '0', '0']);
	// The whole table stands on a phone, a line to a row.
	await page.setViewportSize({ width: 360, height: 800 });
	const table = page.getByRole('region', { name: 'Last 7 days' });
	expect(await table.evaluate((e) => e.scrollWidth - e.clientWidth)).toBe(0);
	const heights = await table.locator('tbody tr').evaluateAll((all) => all.map((e) => e.getBoundingClientRect().height));
	expect(Math.max(...heights)).toBeLessThan(50);
	await page.getByRole('link', { name: 'Set daily targets' }).click();
	await expect(page).toHaveURL('/profile');
});

test('quick adds log water now', async ({ browser, page }) => {
	await freshMember(browser, page);
	await hydrated(page, '/intake');
	const today = card(page, 'Today');
	await page.getByRole('button', { name: '+250 ml' }).click();
	await expect(page.getByText('Water added').last()).toBeVisible();
	await expect(today.getByText('Water 250 ml', { exact: true })).toBeVisible();
	await page.getByRole('button', { name: '+500 ml' }).click();
	await expect(today.getByText('Water 750 ml', { exact: true })).toBeVisible();
	await expect(card(page, 'Entries today').getByRole('link')).toHaveCount(2);
});

test('water in US fl oz', async ({ browser, page }) => {
	await freshMember(browser, page);
	await hydrated(page, '/intake');
	const today = card(page, 'Today');
	await page.getByRole('button', { name: '+250 ml' }).click();
	await expect(today.getByText('Water 250 ml', { exact: true })).toBeVisible();
	await page.goto('/profile');
	await page.getByRole('radio', { name: 'US fl oz' }).check();
	await save(page);
	await hydrated(page, '/intake');
	await expect(page.getByRole('button', { name: '+8 fl oz' })).toBeVisible();
	await expect(page.getByRole('button', { name: '+16 fl oz' })).toBeVisible();
	await expect(card(page, 'Entries today').getByRole('link', { name: /Water 8\.45 fl oz$/ })).toBeVisible();
	await page.getByRole('button', { name: '+8 fl oz' }).click();
	await expect(today.getByText('Water 16.45 fl oz', { exact: true })).toBeVisible();
	await page.getByRole('button', { name: '+8 fl oz' }).click();
	await expect(today.getByText('Water 24.45 fl oz', { exact: true })).toBeVisible();
	await page.goto('/profile');
	await page.getByRole('radio', { name: 'ml', exact: true }).check();
	await save(page);
	await page.goto('/intake');
	await expect(card(page, 'Today').getByText('Water 724 ml', { exact: true })).toBeVisible();
});

test('edit and delete an entry', async ({ browser, page }) => {
	await freshMember(browser, page);
	await hydrated(page, '/intake');
	await page.getByRole('link', { name: 'Add protein' }).click();
	const add = page.getByRole('dialog', { name: 'Add protein' });
	await add.getByLabel('Amount (g)').fill('30');
	await add.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByText('Protein added').last()).toBeVisible();
	const entries = card(page, 'Entries today');
	await entries.getByRole('link', { name: /Protein 30 g$/ }).click();
	const edit = page.getByRole('dialog', { name: 'Edit protein' });
	await expect(edit.getByText(SENTENCE)).toBeVisible();
	await expect(edit.getByLabel('Amount (g)')).toHaveValue('30');
	await edit.getByLabel('Amount (g)').fill('35');
	await edit.getByLabel('Time').fill('00:00');
	await edit.getByRole('button', { name: 'Save' }).click();
	await expect(edit).toBeHidden();
	await expect(page.getByText('Protein saved').last()).toBeVisible();
	await expect(entries.getByRole('link', { name: /^00:00 Protein 35 g$/ })).toBeVisible();

	await entries.getByRole('link', { name: /Protein 35 g$/ }).click();
	await edit.getByText('Delete this entry', { exact: true }).click();
	await expect(edit.getByText('The entry is removed from your record.')).toBeVisible();
	await edit.getByRole('button', { name: 'Yes, delete this entry' }).click();
	await expect(edit).toBeHidden();
	await expect(page.getByText('Protein deleted').last()).toBeVisible();
	await expect(entries.getByRole('link')).toHaveCount(0);
	await expect(page.getByText('Nothing logged today.')).toBeVisible();
});

test('saving the profile keeps the daily targets', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/profile');
	await page.getByRole('radio', { name: 'US fl oz' }).check();
	await save(page);
	await page.getByLabel('Protein (g)').fill('120');
	await page.getByLabel('Calories (kcal)').fill('1800');
	await page.getByLabel('Water (US fl oz)').fill('67.65');
	await save(page);
	// Each switch saves the field as it was drawn: 67.65 fl oz is kept exactly, shown 2001 ml, and back again.
	await page.getByRole('radio', { name: 'ml', exact: true }).check();
	await save(page);
	await expect(page.getByLabel('Water (ml)')).toHaveValue('2001');
	await expect(page.getByLabel('Protein (g)')).toHaveValue('120');
	await expect(page.getByLabel('Calories (kcal)')).toHaveValue('1800');
	await save(page);
	await page.getByRole('radio', { name: 'US fl oz' }).check();
	await save(page);
	await expect(page.getByLabel('Water (US fl oz)')).toHaveValue('67.65');
	await expect(page.getByLabel('Protein (g)')).toHaveValue('120');
	await expect(page.getByLabel('Calories (kcal)')).toHaveValue('1800');
	await page.getByLabel('Protein (g)').fill('');
	await save(page);
	await page.goto('/intake');
	await expect(card(page, 'Today').getByText('Protein 0 g', { exact: true })).toBeVisible();
	await expect(card(page, 'Today').getByText('Water 0 of 67.65 fl oz', { exact: true })).toBeVisible();
});

test("editing a water entry's time keeps its fl oz amount", async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/profile');
	await page.getByRole('radio', { name: 'US fl oz' }).check();
	await save(page);
	await hydrated(page, '/intake');
	await page.getByRole('link', { name: 'Add water' }).click();
	const add = page.getByRole('dialog', { name: 'Add water' });
	await add.getByLabel('Amount (US fl oz)').fill('67.65');
	await add.getByRole('button', { name: 'Save' }).click();
	await expect(add).toBeHidden();
	const entries = card(page, 'Entries today');
	await entries.getByRole('link', { name: /Water 67\.65 fl oz$/ }).click();
	const edit = page.getByRole('dialog', { name: 'Edit water' });
	await edit.getByLabel('Time').fill('00:00');
	await edit.getByRole('button', { name: 'Save' }).click();
	await expect(edit).toBeHidden();
	await expect(entries.getByRole('link', { name: /^00:00 Water 67\.65 fl oz$/ })).toBeVisible();
	// Edited while shown in ml, the amount is kept as typed: back in fl oz it is still 67.65, not 67.66.
	await page.goto('/profile');
	await page.getByRole('radio', { name: 'ml', exact: true }).check();
	await save(page);
	await hydrated(page, '/intake');
	await entries.getByRole('link', { name: /Water 2001 ml$/ }).click();
	await edit.getByLabel('Time').fill('00:01');
	await edit.getByRole('button', { name: 'Save' }).click();
	await expect(edit).toBeHidden();
	await page.goto('/profile');
	await page.getByRole('radio', { name: 'US fl oz' }).check();
	await save(page);
	await page.goto('/intake');
	await expect(entries.getByRole('link', { name: /^00:01 Water 67\.65 fl oz$/ })).toBeVisible();
});

// Same-text refusals: wait for each POST so a stale message cannot satisfy the next check.
async function saveAndWait(page: Page) {
	await Promise.all([
		page.waitForResponse((r) => r.request().method() === 'POST'),
		page.getByRole('button', { name: 'Save' }).click()
	]);
}

test('a fractional or comma amount asks for a whole number', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/intake/new?kind=protein');
	await page.getByLabel('Amount (g)').fill('22.5');
	await saveAndWait(page);
	await expect(page.getByText('Enter a whole number from 1 to 1000 g').first()).toBeVisible();
	await page.getByLabel('Amount (g)').fill('1,200');
	await saveAndWait(page);
	await expect(page.getByText('Enter a whole number from 1 to 1000 g').first()).toBeVisible();
	await page.getByLabel('Amount (g)').fill('1001');
	await saveAndWait(page);
	await expect(page.getByText('Enter an amount from 1 to 1000 g').first()).toBeVisible();
	await page.goto('/intake/new?kind=calories');
	await page.getByLabel('Amount (kcal)').fill('450.5');
	await saveAndWait(page);
	await expect(page.getByText('Enter a whole number from 1 to 20000 kcal').first()).toBeVisible();
	await page.goto('/profile');
	await page.getByLabel('Protein (g)').fill('120.5');
	await saveAndWait(page);
	await expect(page.getByText('Enter a whole number target from 1 to 1000 g').first()).toBeVisible();
	await page.getByLabel('Protein (g)').fill('1001');
	await saveAndWait(page);
	await expect(page.getByText('Enter a target from 1 to 1000 g').first()).toBeVisible();
});

test('an unknown kind is not found, and so is another person\'s entry', async ({ browser, page }) => {
	await freshMember(browser, page);
	expect((await page.goto('/intake/new?kind=sugar'))?.status()).toBe(404);
	expect((await page.goto('/intake/new'))?.status()).toBe(404);
	await page.goto('/intake/new?kind=protein');
	await page.getByLabel('Amount (g)').fill('30');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/intake');
	const href = await card(page, 'Entries today').getByRole('link', { name: /Protein 30 g$/ }).getAttribute('href');
	expect((await page.goto(href ?? ''))?.status()).toBe(200);

	const other = await (await browser.newContext()).newPage();
	await signInMember(other, await createMember(browser));
	await welcome(other);
	expect((await other.goto(href ?? ''))?.status()).toBe(404);
	expect((await other.goto('/intake/00000000000000000000000000000000'))?.status()).toBe(404);
	await other.context().close();
});

test.describe('without JavaScript', () => {
	test.use({ javaScriptEnabled: false });
	test('the add form is its own page and refuses an empty amount', async ({ browser, page }) => {
		await freshMember(browser, page);
		await page.goto('/intake/new?kind=protein');
		await expect(page.getByRole('heading', { level: 1, name: 'Add protein' })).toBeVisible();
		await expect(page.getByText(SENTENCE)).toBeVisible();
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page.getByText('Enter an amount from 1 to 1000 g').first()).toBeVisible();
		await page.getByLabel('Amount (g)').fill('30');
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page).toHaveURL('/intake');
		await expect(card(page, 'Entries today').getByRole('link', { name: /Protein 30 g$/ })).toBeVisible();
	});

	test('a quick add posts and lands back on the Intake page with the new total', async ({ browser, page }) => {
		await freshMember(browser, page);
		await page.goto('/intake');
		await page.getByRole('button', { name: '+250 ml' }).click();
		await expect(page).toHaveURL('/intake');
		await expect(card(page, 'Today').getByText('Water 250 ml', { exact: true })).toBeVisible();
	});
});

test('the timeline shows intake rows and the day total', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/intake/new?kind=protein');
	await page.getByLabel('Amount (g)').fill('30');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/intake');
	await page.getByRole('button', { name: '+250 ml' }).click();
	await expect(page.getByText('Water 250 ml', { exact: true }).first()).toBeVisible();

	await hydrated(page, '/timeline');
	await expect(page.getByRole('link', { name: /Protein · 30 g$/ })).toBeVisible();
	await expect(page.getByText('Day total: protein 30 g · calories 0 kcal · water 250 ml', { exact: true })).toBeVisible();
	await page.getByRole('link', { name: /Protein · 30 g$/ }).click();
	await expect(page.getByRole('dialog', { name: 'Edit protein' })).toBeVisible();
	await page.keyboard.press('Escape');

	await page.getByRole('checkbox', { name: 'Intake', exact: true }).uncheck();
	await expect(page).toHaveURL(/types=/);
	await expect(page.getByRole('link', { name: /Protein · 30 g$/ })).toHaveCount(0);
	await expect(page.getByText(/Day total/)).toHaveCount(0);
});

test("Home's Today block", async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/intake/new?kind=protein');
	await page.getByLabel('Amount (g)').fill('30');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/intake');

	await hydrated(page, '/');
	const today = card(page, 'Today');
	await expect(today.getByText('Protein 30 g', { exact: true })).toBeVisible();
	await expect(today.getByText('Calories 0 kcal', { exact: true })).toBeVisible();
	await expect(today.getByText('Water 0 ml', { exact: true })).toBeVisible();
	await today.getByRole('link', { name: 'Add water' }).click();
	const sheet = page.getByRole('dialog', { name: 'Add water' });
	await sheet.getByLabel('Amount (ml)').fill('500');
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet).toBeHidden();
	await expect(today.getByText('Water 500 ml', { exact: true })).toBeVisible();
	await expect(card(page, 'Latest entries').getByRole('link', { name: /Protein · 30 g$/ })).toBeVisible();

	await page.goto('/profile');
	await page.getByLabel('Protein (g)').fill('120');
	await save(page);
	await page.goto('/');
	await expect(card(page, 'Today').getByText('Protein 30 of 120 g', { exact: true })).toBeVisible();
});
