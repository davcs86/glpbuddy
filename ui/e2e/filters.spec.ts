import { expect, test } from '@playwright/test';
import { addMedication, freshMember, hydrated } from './glp-setup';

test('a chip on Timeline shows its kind at once and keeps the focus; with none ticked every kind is shown', async ({
	browser,
	page
}) => {
	await freshMember(browser, page);
	await page.goto('/weight/new');
	await page.getByLabel('Weight (kg)').fill('80');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/weight');
	await hydrated(page, '/timeline');
	const show = page.getByRole('group', { name: 'Show' });
	const chip = (name: string) => show.getByRole('checkbox', { name, exact: true });
	await expect(page.getByRole('main').getByRole('button', { name: /^Show/ })).toHaveCount(0);
	const weight = page.getByRole('link', { name: /Weight · 80 kg/ });
	await expect(weight).toBeVisible();

	await chip('Weight').focus();
	await page.keyboard.press('Space');
	await expect(page).toHaveURL(/types=dose&types=side_effect&types=intake$/);
	await expect(weight).toHaveCount(0);
	await expect(chip('Weight')).toBeFocused();
	await expect(chip('Weight')).not.toBeChecked();
	for (const name of ['Doses', 'Side effects']) {
		await chip(name).uncheck();
		await expect(page).not.toHaveURL(name === 'Doses' ? /types=dose/ : /types=side_effect/);
	}
	await chip('Intake').press('Space');
	await expect(page).toHaveURL(/\?range=30d$/);
	await expect(weight).toBeVisible();
	for (const name of ['Doses', 'Weight', 'Side effects', 'Intake']) await expect(chip(name)).toBeChecked();

	// 44 px each, and no wider than a phone.
	await page.setViewportSize({ width: 320, height: 800 });
	for (const label of await show.locator('label').all()) {
		const box = await label.boundingBox();
		expect(box?.height).toBeGreaterThanOrEqual(44);
		expect((box?.x ?? 0) + (box?.width ?? 0)).toBeLessThanOrEqual(320);
	}

	await page.getByRole('link', { name: 'Custom' }).click();
	await page.getByLabel('To', { exact: true }).fill('2026-01-31');
	await page.getByLabel('From', { exact: true }).fill('2026-01-01');
	await page.getByRole('button', { name: 'Show these dates' }).click();
	await expect(page).toHaveURL(/from=2026-01-01&to=2026-01-31/);
	await expect(weight).toHaveCount(0);
});

test.describe('without JavaScript', () => {
	test.use({ javaScriptEnabled: false });
	test('the filters keep a Show button', async ({ browser, page }) => {
		await freshMember(browser, page);
		await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
		await page.goto('/doses/new');
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page).toHaveURL('/timeline');
		const dose = page.getByRole('link', { name: /Dose · Ozempic/ });
		await expect(dose).toBeVisible();
		await page.getByRole('checkbox', { name: 'Doses' }).uncheck();
		await page.getByRole('button', { name: 'Show', exact: true }).click();
		await expect(page).toHaveURL(/types=weight/);
		await expect(dose).toHaveCount(0);
		await page.goto('/level');
		await page.getByRole('checkbox', { name: 'Show side effects' }).check();
		await page.getByRole('button', { name: 'Show', exact: true }).click();
		await expect(page).toHaveURL(/effects=1/);
	});
});
