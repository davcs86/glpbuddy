import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { addMedication, freshMember, hydrated } from './glp-setup';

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
	await expect(sheet.getByRole('radio', { name: next })).toBeChecked();
	await expect(sheet.getByRole('button', { name: next })).toHaveAttribute('aria-pressed', 'true');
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
	await expect(sheet.getByRole('radio', { name: 'Left thigh, not used yet' })).toBeChecked();
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByText('Abdomen, upper right · not used yet')).toBeVisible();
	await page.goto('/sites');
	await expect(page.getByText('Next: Abdomen, upper right')).toBeVisible();
});

test('a dose is edited and deleted from the timeline', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await page.goto('/doses/new');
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

test.describe('without JavaScript', () => {
	test.use({ javaScriptEnabled: false });

	test('the dose form is a page: the site is a radio group, a future time is refused, a pill takes no site', async ({
		browser,
		page
	}) => {
		await freshMember(browser, page);
		await addMedication(page, 'Ozempic (semaglutide, injection)');
		await addMedication(page, 'Rybelsus (semaglutide, pill)', '3 mg');
		await page.goto('/doses/new');
		await expect(page.getByRole('heading', { level: 1, name: 'Log dose' })).toBeVisible();
		await expect(page.getByRole('button', { name: /Abdomen/ })).toHaveCount(0);
		await expect(page.getByRole('radio', { name: 'Abdomen, upper left, not used yet, Next' })).toBeChecked();
		await page.getByRole('radio', { name: 'Ozempic' }).check();
		await page.getByLabel('Amount').fill('0.25');
		await page.getByLabel('Date').fill('2099-01-01');
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page.getByText("The time can't be in the future.").first()).toBeVisible();
		await expect(page.getByLabel('Amount')).toHaveValue('0.25');
		await page.getByLabel('Date').fill('2026-01-02');
		await page.getByRole('radio', { name: 'Right thigh, not used yet' }).check();
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page).toHaveURL('/timeline');
		await page.goto('/timeline?range=custom&from=2026-01-01&to=2026-01-03');
		await expect(page.getByRole('link', { name: /Dose · Ozempic 0\.25 mg · Right thigh/ })).toBeVisible();

		await page.goto('/doses/new');
		await page.getByRole('radio', { name: 'Rybelsus' }).check();
		await page.getByLabel('Amount').fill('3');
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page).toHaveURL('/timeline');
		await expect(page.getByRole('link', { name: 'Dose · Rybelsus 3 mg', exact: false })).toBeVisible();
		await expect(page.getByRole('link', { name: /Rybelsus 3 mg · / })).toHaveCount(0);
	});
});
