import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { addMedication, freshMember, hydrated } from './glp-setup';

async function axeClean(page: Page) {
	for (const width of [390, 1280]) {
		await page.setViewportSize({ width, height: 844 });
		expect((await new AxeBuilder({ page }).analyze()).violations, `axe at ${width} px`).toEqual([]);
	}
}

test('Home invites a new person to add a medication; a catalogue one with a preset strength and a custom one are added in the sheet', async ({
	browser,
	page
}) => {
	await freshMember(browser, page);
	await expect(page.getByText('Add your medication to start.')).toBeVisible();
	await expect(page.getByRole('link', { name: 'Add your medication' })).toHaveAttribute('href', '/medications/new');
	await hydrated(page, '/medications');
	await expect(page.getByRole('heading', { level: 1, name: 'Medications' })).toBeVisible();
	await expect(page.getByText('No medications yet.')).toBeVisible();
	await axeClean(page);

	await page.getByRole('link', { name: 'Add medication' }).click();
	const sheet = page.getByRole('dialog', { name: 'Add medication' });
	await expect(sheet).toBeVisible();
	// The line without a brand says so, after the brands of its substance.
	await sheet.getByLabel('Search brand or generic name').fill('semaglutide');
	const shown = await sheet.getByRole('radio', { name: /, injection\)$|\(injection\)$/ }).evaluateAll((all) =>
		all.map((e) => (e as HTMLInputElement).labels?.[0]?.textContent?.trim())
	);
	expect(shown).toEqual(['Ozempic (semaglutide, injection)', 'Wegovy (semaglutide, injection)', 'Semaglutide, no brand (injection)']);
	await sheet.getByLabel('Search brand or generic name').fill('ozem');
	await expect(sheet.getByRole('radio', { name: 'Mounjaro (tirzepatide, injection)' })).toHaveCount(0);
	await sheet.getByRole('radio', { name: 'Ozempic (semaglutide, injection)' }).check();
	await sheet.getByRole('radio', { name: '0.25 mg', exact: true }).check();
	await axeClean(page);
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByText('Medication added')).toBeVisible();
	await expect(page.getByText('Ozempic · injection')).toBeVisible();

	await page.getByRole('link', { name: 'Add medication' }).click();
	await sheet.getByLabel('Search brand or generic name').fill('nothing like this');
	await expect(sheet.getByText('No medication matches.')).toBeVisible();
	await sheet.getByRole('radio', { name: 'Something else' }).check();
	await sheet.getByLabel('Name', { exact: true }).fill('My compound');
	await sheet.getByRole('radio', { name: 'Pill' }).check();
	await sheet.getByRole('radio', { name: 'mcg' }).check();
	await sheet.getByLabel('Half-life, in hours').fill('100');
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet.getByText('Enter both values or neither').first()).toBeVisible();
	await sheet.getByLabel('Time to peak, in hours').fill('2');
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByText('My compound · pill')).toBeVisible();

	// The preset strength prefills the first dose.
	await hydrated(page, '/doses/new');
	await page.getByRole('radio', { name: 'Ozempic' }).check();
	await expect(page.getByLabel('Amount')).toHaveValue('0.25');
});

test('an archived medication keeps its doses on the timeline, and is restored', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Mounjaro (tirzepatide, injection)', '2.5 mg');
	await hydrated(page, '/doses/new');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/timeline');
	await expect(page.getByRole('link', { name: /Dose · Mounjaro 2\.5 mg · Abdomen, upper left/ })).toBeVisible();

	await hydrated(page, '/medications');
	await expect(page.getByRole('link', { name: 'Edit Mounjaro' })).toHaveCount(0);
	await page.getByRole('link', { name: 'Archive Mounjaro' }).click();
	const sheet = page.getByRole('dialog', { name: 'Archive medication' });
	await expect(sheet.getByText('Change the amount in its schedule.')).toBeVisible();
	await expect(sheet.getByText('Its schedule ends. Its doses stay on your timeline.')).toBeVisible();
	await axeClean(page);
	await sheet.getByRole('button', { name: 'Archive' }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByText('Medication archived')).toBeVisible();
	await expect(page.getByRole('heading', { level: 2, name: 'Archived' })).toBeVisible();
	await expect(page.getByText(/Mounjaro · .* to .* · 1 dose/)).toBeVisible();
	await axeClean(page);

	await page.goto('/timeline');
	await expect(page.getByRole('link', { name: /Dose · Mounjaro 2\.5 mg/ })).toBeVisible();
	await page.goto('/');
	await expect(page.getByText('Add your medication to start.')).toBeVisible();

	await hydrated(page, '/medications');
	await page.getByRole('button', { name: 'Restore Mounjaro' }).click();
	await expect(page.locator('[data-sonner-toast]').last()).toHaveText(/^\s*Medication restored\s*$/);
	await expect(page.getByText('Mounjaro · injection')).toBeVisible();
	await expect(page.getByRole('heading', { level: 2, name: 'Archived' })).toHaveCount(0);
});

test('a medication from the catalogue without a dose offers Delete, and the way to its amount', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Mounjaro (tirzepatide, injection)', '2.5 mg');
	await hydrated(page, '/medications');
	await page.getByRole('link', { name: 'Delete Mounjaro' }).click();
	const sheet = page.getByRole('dialog', { name: 'Delete medication' });
	await sheet.getByRole('link', { name: 'Schedule' }).click();
	const schedule = page.getByRole('dialog', { name: 'Schedule for Mounjaro' });
	await expect(schedule.getByLabel('Step 1 (mg)')).toHaveValue('2.5');
	await schedule.getByRole('button', { name: 'Cancel' }).click();
	await expect(schedule).toBeHidden();
	await hydrated(page, '/medications');
	await page.getByRole('link', { name: 'Delete Mounjaro' }).click();
	await expect(sheet.getByText('It has no doses. Deleting it can’t be undone.')).toBeVisible();
	await sheet.getByRole('button', { name: 'Yes, delete this medication' }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByText('No medications yet.')).toBeVisible();
});

test('on a phone the whole label of Delete is inside its button', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Mounjaro (tirzepatide, injection)', '2.5 mg');
	await hydrated(page, '/medications');
	await page.getByRole('link', { name: 'Delete Mounjaro' }).click();
	const button = page.getByRole('dialog').getByRole('button', { name: 'Yes, delete this medication' });
	for (const [width, size] of [[360, 100], [390, 100], [430, 100], [360, 200]] as const) {
		await page.setViewportSize({ width, height: 800 });
		await page.evaluate((percent) => (document.documentElement.style.fontSize = `${percent}%`), size);
		const beyond = await button.evaluate((b) => b.scrollWidth - b.clientWidth);
		expect(beyond, `${width} px, ${size} %`).toBe(0);
	}
});

test.describe('without JavaScript', () => {
	test.use({ javaScriptEnabled: false });

	test('Add medication is its own page: it refuses no choice, adds a custom one, which is deleted while it has no dose', async ({
		browser,
		page
	}) => {
		await freshMember(browser, page);
		await page.goto('/medications/new');
		await expect(page.getByRole('heading', { level: 1, name: 'Add medication' })).toBeVisible();
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page.getByText('Choose a medication').first()).toBeVisible();
		await page.getByRole('radio', { name: 'Something else' }).check();
		await page.getByLabel('Name', { exact: true }).fill('Weekly custom');
		await page.getByLabel('Half-life, in hours').fill('10');
		await page.getByLabel('Time to peak, in hours').fill('15');
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(
			page.getByText('This time to peak is too long for this half-life to draw a curve.').first()
		).toBeVisible();
		await page.getByLabel('Time to peak, in hours').fill('');
		await page.getByLabel('Half-life, in hours').fill('');
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page).toHaveURL('/medications');
		await expect(page.getByText('Weekly custom · injection')).toBeVisible();

		await page.getByRole('link', { name: 'Edit Weekly custom' }).click();
		await expect(page.getByRole('heading', { level: 1, name: 'Edit medication' })).toBeVisible();
		await page.getByLabel('Name', { exact: true }).fill('Weekly, renamed');
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page.getByText('Weekly, renamed · injection')).toBeVisible();
		await page.getByRole('link', { name: 'Edit Weekly, renamed' }).click();
		await page.getByText('Delete this medication', { exact: true }).click();
		await page.getByRole('button', { name: 'Yes, delete this medication' }).click();
		await expect(page).toHaveURL('/medications');
		await expect(page.getByText('No medications yet.')).toBeVisible();
	});
});
