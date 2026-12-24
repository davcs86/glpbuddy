import { expect, test, type Locator, type Page } from '@playwright/test';
import { addMedication, createMember, freshMember, hydrated, signInMember, welcome } from './glp-setup';

const errors = (page: Page) => page.locator('[data-slot=form-error-summary]');

/** Saves a refused form: the focus is on field, and the summary's link leads back to it. */
async function refused(page: Page, field: Locator, message: string, button = 'Save') {
	const press = page.getByRole('button', { name: button, exact: true });
	await press.click();
	await expect(field).toBeFocused();
	await expect(field).toBeInViewport();
	const link = errors(page).getByRole('link', { name: message });
	await press.focus();
	await link.click();
	await expect(field).toBeFocused();
}

test('a refused form puts the focus on its first field with a message, and each message leads to its field', async ({
	browser,
	page
}) => {
	const who = await createMember(browser);
	await signInMember(page, who);
	await expect(page.getByRole('heading', { level: 1, name: 'Welcome to glpbuddy' })).toBeVisible();
	await page.waitForLoadState('networkidle');
	await refused(page, page.getByLabel('Display name'), 'Enter your name', 'Start');
	await welcome(page);

	await page.setViewportSize({ width: 390, height: 844 });
	await hydrated(page, '/profile');
	await page.getByLabel('Display name').fill('');
	await refused(page, page.getByLabel('Display name'), 'Enter your name');
	await hydrated(page, '/weight/new');
	await refused(page, page.getByLabel('Weight (kg)'), 'Enter a weight');
	await hydrated(page, '/intake/new?kind=protein');
	await refused(page, page.getByLabel('Amount (g)'), 'Enter');
	await hydrated(page, '/side-effects/new');
	await refused(page, page.getByRole('checkbox', { name: 'Nausea', exact: true }), 'Choose what you felt');
	await hydrated(page, '/medications/new');
	await refused(page, page.getByRole('radio').first(), 'Choose');

	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await addMedication(page, 'Rybelsus (semaglutide, pill)', '3 mg');
	await hydrated(page, '/doses/new');
	await page.getByLabel('Amount').fill('');
	await refused(page, page.getByLabel('Amount'), 'Enter');
});

test('a dose and a schedule have their unit beside the number, and two columns on a wide page', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	const box = async (l: Locator) => (await l.boundingBox()) ?? { x: 0, y: 0, width: 0, height: 0 };
	await page.setViewportSize({ width: 1280, height: 900 });

	await hydrated(page, '/doses/new');
	const amount = page.getByLabel('Amount');
	await expect(amount).toHaveAccessibleDescription('mg');
	const unit = await box(page.getByText('mg', { exact: true }));
	expect(unit.x).toBeGreaterThan((await box(amount)).x);
	expect(Math.abs(unit.y + unit.height / 2 - (await box(amount)).y - (await box(amount)).height / 2)).toBeLessThan(2);
	const note = page.getByLabel('Note');
	expect((await box(note)).x).toBeGreaterThan((await box(amount)).x + 448);
	expect((await box(note)).width).toBeLessThanOrEqual(448);
	await page.setViewportSize({ width: 1024, height: 900 });
	expect((await box(note)).x).toBe((await box(amount)).x);

	await page.setViewportSize({ width: 1280, height: 900 });
	await hydrated(page, '/medications');
	const schedule = await page.getByRole('link', { name: 'Set a schedule Ozempic' }).getAttribute('href');
	await hydrated(page, schedule ?? '');
	const every = page.getByLabel('Every');
	await expect(every).toHaveAccessibleDescription('days');
	expect((await box(page.getByRole('group', { name: 'Remind me' }))).x).toBeGreaterThan((await box(every)).x + 448);

	await hydrated(page, '/medications/new');
	const half = page.getByLabel('Half-life, in hours');
	await expect(half).toBeHidden();
	await page.getByRole('radio', { name: 'Something else' }).check();
	await expect(half).toBeVisible();
	expect((await box(half)).x).toBeGreaterThan((await box(page.getByLabel('Name', { exact: true }))).x + 400);
});

test('until the profile exists the navigation holds Home and Account', async ({ browser, page }) => {
	const who = await createMember(browser);
	await signInMember(page, who);
	await expect(page.getByRole('heading', { level: 1, name: 'Welcome to glpbuddy' })).toBeVisible();
	const nav = page.getByRole('navigation', { name: 'Primary' });
	// The first link is the app's name.
	const names = async () => (await nav.getByRole('link').allTextContents()).map((t) => t.trim()).slice(1);
	await page.setViewportSize({ width: 1280, height: 900 });
	expect(await names()).toEqual(['Home', 'Account']);
	await nav.getByRole('link', { name: 'Account' }).click();
	await expect(page.getByText(`Signed in as ${who.username}`)).toBeVisible();
	expect(await names()).toEqual(['Home', 'Account']);
	await nav.getByRole('link', { name: 'Home' }).click();
	await expect(page.getByText(`Signed in as ${who.username}`)).toBeVisible();
	await welcome(page);
	await expect(nav.getByRole('link', { name: 'Timeline' })).toBeVisible();
	await expect(page.getByText(/^Signed in as/)).toHaveCount(0);
});

test('what follows the title of a page stands 18 px under it', async ({ browser, page }) => {
	await freshMember(browser, page);
	const paths = ['', 'timeline', 'insights', 'medications', 'weight', 'level', 'side-effects', 'side-effects/names', 'intake'];
	for (const path of [...paths, 'sites', 'export', 'recap', 'notifications', 'profile', 'profile/erase']) {
		await page.goto(`/${path}`);
		const gap = await page
			.locator('[data-slot=page-header]')
			.evaluate((h) => h.nextElementSibling!.getBoundingClientRect().top - h.getBoundingClientRect().bottom);
		expect(gap, path).toBe(18);
	}
});
