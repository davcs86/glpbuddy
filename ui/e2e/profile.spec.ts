import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import { member, person, signIn } from './env';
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
	await expect(page.getByText('Profile saved')).toBeVisible();
	await page.reload();
	await expect(page.getByLabel('Display name')).toHaveValue('Sam R');
	await expect(page.getByLabel('Time zone')).toHaveValue('America/Mexico_City');
	await expect(page.getByRole('radio', { name: 'st and lb' })).toBeChecked();
	for (const width of [390, 1280]) {
		await page.setViewportSize({ width, height: 844 });
		await axeClean(page);
	}
});

test('units stand side by side, and each sentence stands under the field it is about', async ({ browser, page }) => {
	const who = await createMember(browser);
	await signInMember(page, who);
	const later = page.getByText('You can change it later in Profile.');
	const y = async (locator: import('@playwright/test').Locator) => (await locator.boundingBox())?.y ?? -1;
	const sideBySide = async () => {
		for (const width of [320, 360, 390, 1280]) {
			await page.setViewportSize({ width, height: 844 });
			for (const legend of ['Weight', 'Height', 'Water']) {
				const rows = page.getByRole('group', { name: legend, exact: true }).locator('label');
				const boxes = await Promise.all((await rows.all()).map((r) => r.boundingBox()));
				expect(new Set(boxes.map((b) => b?.y)).size, `${legend} at ${width} px`).toBe(1);
				for (const b of boxes) expect(b?.height, `${legend} at ${width} px`).toBeGreaterThanOrEqual(48);
			}
			expect(await page.evaluate(() => document.documentElement.scrollWidth - innerWidth), `${width} px`).toBe(0);
		}
	};
	await expect(later).toBeVisible();
	await sideBySide();
	await welcome(page);

	await page.goto('/profile');
	await expect(later).toHaveCount(0);
	await sideBySide();
	const zone = await y(page.getByText('Future doses keep their clock time in the new time zone. Past entries do not move.'));
	const units = await y(page.getByText('Your entries are kept exactly as you typed them and shown in the new unit.'));
	expect(zone).toBeGreaterThan(await y(page.getByLabel('Time zone')));
	expect(zone).toBeLessThan(await y(page.getByRole('radio', { name: 'kg', exact: true })));
	expect(units).toBeGreaterThan(await y(page.getByRole('radio', { name: 'US fl oz' })));
	expect(units).toBeLessThan(await y(page.getByLabel('Height (cm)')));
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

test('an account without a role is told that it has none', async ({ page }) => {
	await signIn(page, member);
	await page.goto('/');
	await expect(page.getByText('This account has no role yet. Ask an administrator to give you one.')).toBeVisible();
	await expect(page.getByText(/manages people/)).toHaveCount(0);
	await expect(page.getByRole('main').getByRole('link')).toHaveCount(0);
	await expect(page.getByRole('main').getByRole('button')).toHaveCount(0);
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
		await expect(page.getByText('Profile saved')).toBeVisible();
		await expect(page.getByLabel('Time zone')).toHaveValue('Europe/Madrid');
		await expect(page.getByRole('radio', { name: 'US fl oz' })).toBeChecked();
	});
});
