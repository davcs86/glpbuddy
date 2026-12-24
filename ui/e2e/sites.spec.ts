import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { addMedication, freshMember, hydrated } from './glp-setup';

async function axeClean(page: Page) {
	for (const width of [390, 1280]) {
		await page.setViewportSize({ width, height: 844 });
		expect((await new AxeBuilder({ page }).analyze()).violations, `axe at ${width} px`).toEqual([]);
	}
}

test('with pills only, the sites page says there are no injections', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Rybelsus (semaglutide, pill)');
	await page.goto('/sites');
	await expect(page.getByRole('heading', { level: 1, name: 'Injection sites' })).toBeVisible();
	await expect(page.getByText('You have no injections')).toBeVisible();
	await expect(page.getByRole('img', { name: /Front view/ })).toHaveCount(0);
	await axeClean(page);
});

test('sites are switched off, the next one follows, and the last one stays on', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Mounjaro (tirzepatide, injection)');
	await page.goto('/sites');
	await expect(page.getByText('Next: Abdomen, upper left')).toBeVisible();
	await expect(page.getByText('The next site is the one you used longest ago. You can always pick another.')).toBeVisible();
	await expect(page.getByRole('img', { name: 'Front view of a body with the eight injection sites' })).toBeVisible();
	await axeClean(page);
	for (const label of ['Abdomen, upper left', 'Abdomen, upper right', 'Abdomen, lower left', 'Abdomen, lower right', 'Back of left upper arm', 'Back of right upper arm']) {
		await page.getByRole('checkbox', { name: label }).uncheck();
	}
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByText('Sites saved')).toBeVisible();
	await expect(page.getByText('Next: Left thigh')).toBeVisible();
	await page.getByRole('checkbox', { name: 'Left thigh' }).uncheck();
	await page.getByRole('checkbox', { name: 'Right thigh' }).uncheck();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByText('Keep at least one site')).toBeVisible();
	await page.reload();
	await expect(page.getByText('Next: Left thigh')).toBeVisible();

	// The dose form offers the sites that are on.
	await hydrated(page, '/doses/new');
	await page.getByText('All sites as a list').click();
	await expect(page.getByRole('radio', { name: 'Left thigh, not used yet, Next' })).toBeChecked();
	await expect(page.getByRole('radio', { name: /Abdomen/ })).toHaveCount(0);
});

test.describe('without JavaScript', () => {
	test.use({ javaScriptEnabled: false });

	test('the sites form saves as a page', async ({ browser, page }) => {
		await freshMember(browser, page);
		await addMedication(page, 'Mounjaro (tirzepatide, injection)');
		await page.goto('/sites');
		await page.getByRole('checkbox', { name: 'Abdomen, upper left' }).uncheck();
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page.getByText('Sites saved')).toBeVisible();
		await expect(page.getByText('Next: Abdomen, upper right')).toBeVisible();
	});
});
