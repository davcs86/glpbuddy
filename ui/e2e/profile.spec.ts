import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import { person, signIn } from './env';
import { createMember, signInMember, welcome } from './glp-setup';

const OPERATOR = 'The person who operates the server glpbuddy runs on could read its database and its backups.';

async function axeClean(page: import('@playwright/test').Page) {
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
}

test('a new member is welcomed on Home, which creates their profile', async ({ browser, page }) => {
	const who = await createMember(browser);
	await signInMember(page, who);
	await expect(page).toHaveURL('/');
	await expect(page.getByText(OPERATOR)).toBeVisible();
	for (const width of [390, 1280]) {
		await page.setViewportSize({ width, height: 844 });
		await axeClean(page);
	}
	await welcome(page);
	await page.goto('/profile');
	await expect(page.getByLabel('Display name')).toHaveValue('Sam');
	await expect(page.getByLabel('Time zone')).toHaveValue('Europe/Madrid');
	await page.goto('/');
	await expect(page.getByRole('heading', { level: 1, name: 'Home' })).toBeVisible();
});

test('profile edits persist, and the page is not cached', async ({ browser, page }) => {
	const who = await createMember(browser);
	await signInMember(page, who);
	await welcome(page);
	const res = await page.goto('/profile');
	expect(res?.headers()['cache-control']).toContain('no-store');
	await expect(page.getByText(OPERATOR)).toBeVisible();
	await expect(page.getByText('Future doses keep their clock time in the new time zone. Past entries do not move.')).toBeVisible();
	await expect(page.getByText('Your entries are kept exactly as you typed them and shown in the new unit.')).toBeVisible();
	await page.getByLabel('Display name').fill('Sam R');
	await page.getByLabel('Time zone').selectOption('America/Mexico_City');
	await page.getByRole('radio', { name: 'st and lb' }).check();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByText('Saved')).toBeVisible();
	await page.reload();
	await expect(page.getByLabel('Display name')).toHaveValue('Sam R');
	await expect(page.getByLabel('Time zone')).toHaveValue('America/Mexico_City');
	await expect(page.getByRole('radio', { name: 'st and lb' })).toBeChecked();
	for (const width of [390, 1280]) {
		await page.setViewportSize({ width, height: 844 });
		await axeClean(page);
	}
});

test('a time zone posted by hand that is not one is refused', async ({ browser, page }) => {
	const who = await createMember(browser);
	await signInMember(page, who);
	await welcome(page);
	await page.goto('/profile');
	const res = await page.request.post('/profile', {
		form: { display_name: 'Sam', time_zone: 'Mars/Base', weight_unit: 'kg', height_unit: 'cm', water_unit: 'ml' },
		headers: { origin: new URL(page.url()).origin }
	});
	expect(res.status()).toBe(400);
	await page.reload();
	await expect(page.getByLabel('Time zone')).toHaveValue('Europe/Madrid');
});

test('an account that only manages people sees one card on Home and no record pages', async ({ page }) => {
	await signIn(page, person);
	await expect(page.getByText('This account manages people. It has no record of its own.')).toBeVisible();
	await expect(page.getByRole('link', { name: 'Manage people' })).toHaveAttribute('href', '/admin/users');
	await expect(page.getByRole('link', { name: 'Profile' })).toHaveCount(0);
	await page.goto('/profile');
	await expect(page).toHaveURL('/');
	await axeClean(page);
});

test.describe('without JavaScript', () => {
	test.use({ javaScriptEnabled: false });

	test('the profile form keeps the time zone selected and saves', async ({ browser, page }) => {
		await createMember(browser).then((who) => signInMember(page, who));
		await welcome(page);
		await page.goto('/profile');
		await expect(page.getByLabel('Time zone')).toHaveValue('Europe/Madrid');
		await page.getByRole('radio', { name: 'US fl oz' }).check();
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page.getByText('Saved', { exact: true })).toBeVisible();
		await expect(page.getByLabel('Time zone')).toHaveValue('Europe/Madrid');
		await expect(page.getByRole('radio', { name: 'US fl oz' })).toBeChecked();
	});
});
