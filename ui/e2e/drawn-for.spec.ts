import { expect, test, type Browser, type Page } from '@playwright/test';
import { addMedication, freshMember, hydrated } from './glp-setup';

// A number means what its field was drawn for: a medication's unit, or the person's. Without JavaScript the field does
// not follow a choice made beside it, or a unit changed on another device. The stored rows are read from the export.

type Row = Record<string, unknown>;

/** The rows a table of the person's record holds. */
async function stored(page: Page, table: 'doses' | 'weights' | 'intakes'): Promise<Row[]> {
	const res = await page.request.get('/export/data?format=json');
	expect(res.status()).toBe(200);
	return (await res.json()).tables[table];
}

/** Presses Save and waits for its answer, so that what it stored can be counted. */
const save = (page: Page) =>
	Promise.all([
		page.waitForResponse((r) => r.request().method() === 'POST'),
		page.getByRole('button', { name: 'Save', exact: true }).click()
	]);
const amounts = async (page: Page) => (await stored(page, 'doses')).map((d) => d.amount_minor);

/** Pen X, measured in units, whose last dose was 10, and Mounjaro at 5 mg. */
async function twoMedications(browser: Browser, page: Page) {
	await freshMember(browser, page);
	await page.goto('/medications/new');
	await page.getByRole('radio', { name: 'Something else' }).check();
	await page.getByLabel('Name', { exact: true }).fill('Pen X');
	await page.getByRole('radio', { name: 'units', exact: true }).check();
	await save(page);
	await expect(page).toHaveURL('/medications');
	await page.goto('/doses/new');
	await page.getByLabel('Amount').fill('10');
	await save(page);
	await expect(page).toHaveURL('/timeline');
	await addMedication(page, 'Mounjaro (tirzepatide, injection)', '5 mg');
	expect(await amounts(page)).toEqual([10_000]);
}

const CHECK = 'Check the amount. It is now for Mounjaro, in mg.';

test('a medication chosen in the dose form brings its own amount, and is saved at once', async ({ browser, page }) => {
	await twoMedications(browser, page);
	await hydrated(page, '/doses/new');
	await expect(page.getByRole('radio', { name: 'Pen X' })).toBeChecked();
	await expect(page.getByLabel('Amount')).toHaveValue('10');
	await page.getByRole('radio', { name: 'Mounjaro' }).check();
	await expect(page.getByLabel('Amount')).toHaveValue('5');
	await expect(page.getByLabel('Amount')).toHaveAccessibleDescription('mg');
	await page.getByLabel('Amount').fill('7.5');
	await save(page);
	await expect(page).toHaveURL('/timeline');
	expect((await amounts(page)).sort()).toEqual([10_000, 7500]);
});

test.describe('without JavaScript', () => {
	test.use({ javaScriptEnabled: false });

	test('a dose is not saved with the amount of the medication chosen before', async ({ browser, page }) => {
		await twoMedications(browser, page);
		await page.goto('/doses/new');
		await expect(page.getByRole('radio', { name: 'Pen X' })).toBeChecked();
		await expect(page.getByLabel('Amount')).toHaveValue('10');
		await page.getByRole('radio', { name: 'Mounjaro' }).check();
		await page.getByRole('radio', { name: 'Left thigh' }).check();
		await page.getByLabel('Time', { exact: true }).fill('00:01');
		await page.getByLabel('Note').fill('kept');
		await save(page);
		expect(await amounts(page)).toEqual([10_000]);

		const amount = page.getByLabel('Amount');
		await expect(amount).toHaveAccessibleDescription(new RegExp(`${CHECK}$`));
		await expect(amount).toHaveValue('5');
		await expect(page.getByRole('radio', { name: 'Mounjaro' })).toBeChecked();
		await expect(page.getByRole('radio', { name: 'Left thigh' })).toBeChecked();
		await expect(page.getByLabel('Time', { exact: true })).toHaveValue('00:01');
		await expect(page.getByLabel('Note')).toHaveValue('kept');

		await save(page);
		await expect(page).toHaveURL('/timeline');
		const doses = await stored(page, 'doses');
		expect(doses.map((d) => [d.amount_minor, d.note ?? '']).sort()).toEqual([[10_000, ''], [5000, 'kept']]);
		expect(new Set(doses.map((d) => d.medication_id)).size).toBe(2);
	});

	test('an amount typed for the medication chosen is kept, to be checked once', async ({ browser, page }) => {
		await twoMedications(browser, page);
		await page.goto('/doses/new');
		await page.getByRole('radio', { name: 'Mounjaro' }).check();
		await page.getByLabel('Amount').fill('2.5');
		await save(page);
		expect(await amounts(page)).toEqual([10_000]);
		await expect(page.getByLabel('Amount')).toHaveAccessibleDescription(new RegExp(`${CHECK}$`));
		await expect(page.getByLabel('Amount')).toHaveValue('2.5');
		await save(page);
		await expect(page).toHaveURL('/timeline');
		expect((await amounts(page)).sort()).toEqual([10_000, 2500]);
	});

	test('an edited dose is asked about too', async ({ browser, page }) => {
		await twoMedications(browser, page);
		const before = await stored(page, 'doses');
		await page.goto('/timeline');
		await page.getByRole('link', { name: /Dose · Pen X 10 units/ }).click();
		await page.getByRole('radio', { name: 'Mounjaro' }).check();
		await save(page);
		expect(await stored(page, 'doses')).toEqual(before);
		await expect(page.getByLabel('Amount')).toHaveAccessibleDescription(new RegExp(`${CHECK}$`));
		await expect(page.getByLabel('Amount')).toHaveValue('5');
		await save(page);
		await expect(page).toHaveURL('/timeline');
		expect(await amounts(page)).toEqual([5000]);
	});

	test('the amount of a medication archived meanwhile is not saved for the one that is left', async ({ browser, page }) => {
		await twoMedications(browser, page);
		await page.goto('/doses/new');
		const other = await page.context().newPage();
		await other.goto('/medications');
		await other.getByRole('link', { name: 'Edit Pen X' }).click();
		await other.getByText('Archive this medication').click();
		await other.getByRole('button', { name: 'Archive', exact: true }).click();
		await expect(other).toHaveURL('/medications');
		await other.close();

		await save(page);
		await expect(page.getByText('Choose a medication').first()).toBeVisible();
		await expect(page.getByText('Mounjaro · injection')).toBeVisible();
		await save(page);
		expect(await amounts(page)).toEqual([10_000]);
		await expect(page.getByLabel('Amount')).toHaveAccessibleDescription(new RegExp(`${CHECK}$`));
		await expect(page.getByLabel('Amount')).toHaveValue('5');
	});

	/** Changes the person's units on another device. */
	async function unitsElsewhere(page: Page, weight: string, water: string) {
		const other = await page.context().newPage();
		await other.goto('/profile');
		await other.getByRole('radio', { name: weight, exact: true }).check();
		await other.getByRole('radio', { name: water, exact: true }).check();
		await save(other);
		await expect(other.getByText('Profile saved')).toBeVisible();
		await other.close();
	}

	test('a weight and a water amount refused after the unit changed elsewhere keep the unit they were typed in', async ({
		browser,
		page
	}) => {
		await freshMember(browser, page);
		const refusedThenSaved = async (path: string | null, label: string, value: string, list: string) => {
			if (path) await page.goto(path);
			await page.getByLabel(label, { exact: true }).fill(value);
			const time = await page.getByLabel('Time', { exact: true }).inputValue();
			await page.getByLabel('Time', { exact: true }).fill('');
			await unitsElsewhere(page, 'lb', 'US fl oz');
			await save(page);
			await expect(page.getByText('Enter a date and a time').first()).toBeVisible();
			await page.getByLabel('Time', { exact: true }).fill(time);
			await save(page);
			await expect(page).toHaveURL(list);
			await unitsElsewhere(page, 'kg', 'ml');
		};
		await refusedThenSaved('/weight/new', 'Weight (kg)', '80', '/weight');
		expect((await stored(page, 'weights')).map((w) => [w.grams, w.typed_unit])).toEqual([[80_000, 'kg']]);
		await refusedThenSaved('/intake/new?kind=water', 'Amount (ml)', '250', '/intake');
		expect((await stored(page, 'intakes')).map((i) => [i.amount, i.typed_unit])).toEqual([[250, 'ml']]);

		await page.goto('/weight');
		await page.getByRole('link', { name: /80 kg$/ }).click();
		await refusedThenSaved(null, 'Weight (kg)', '81', '/weight');
		expect((await stored(page, 'weights')).map((w) => [w.grams, w.typed_unit])).toEqual([[81_000, 'kg']]);
		await page.goto('/intake');
		await page.getByRole('link', { name: /Water 250 ml/ }).click();
		await refusedThenSaved(null, 'Amount (ml)', '300', '/intake');
		expect((await stored(page, 'intakes')).map((i) => [i.amount, i.typed_unit])).toEqual([[300, 'ml']]);
	});

	test('a weight in stones and pounds comes back in its two fields', async ({ browser, page }) => {
		await freshMember(browser, page);
		await unitsElsewhere(page, 'st and lb', 'ml');
		await page.goto('/weight/new');
		await page.getByLabel('Weight (st)').fill('12');
		await page.getByLabel('Weight (lb)').fill('8.4');
		await page.getByLabel('Date').fill('');
		await unitsElsewhere(page, 'kg', 'ml');
		await save(page);
		await expect(page.getByLabel('Weight (st)')).toHaveValue('12');
		await expect(page.getByLabel('Weight (lb)')).toHaveValue('8.4');
		expect(await stored(page, 'weights')).toHaveLength(0);
	});
});
