import { expect, test, type Page } from '@playwright/test';
import { freshMember, hydrated } from './glp-setup';

// What a form's answer may do: one toast at a time, nobody moved, nothing typed since the submit lost. An answer is
// held back until the test lets it go.

/** Holds the answer to the next POST of path until the returned function lets it go. */
async function hold(page: Page, path: string) {
	let release = () => {};
	const free = new Promise<void>((resolve) => (release = resolve));
	let sent = () => {};
	const asked = new Promise<void>((resolve) => (sent = resolve));
	await page.route(
		(url) => url.pathname === path,
		async (route) => {
			if (route.request().method() !== 'POST') return route.fallback();
			const response = await route.fetch();
			sent();
			await free;
			await route.fulfill({ response });
		}
	);
	return { asked, release };
}

const toasts = (page: Page) => page.locator('[data-sonner-toast]');

test('a second toast takes the place of the first', async ({ browser, page }) => {
	await freshMember(browser, page);
	await hydrated(page, '/intake');
	await page.getByRole('button', { name: '+250 ml' }).click();
	await expect(page.getByText('Water 250 ml', { exact: true }).first()).toBeVisible();
	await expect(toasts(page)).toHaveCount(1);
	await page.getByRole('button', { name: '+500 ml' }).click();
	await expect(page.getByText('Water 750 ml', { exact: true }).first()).toBeVisible();
	await expect(toasts(page)).toHaveCount(1, { timeout: 2000 });
	await expect(toasts(page)).toHaveText(/Water added/);
});

test('the late answer to a quick add leaves the person where they went, and says it', async ({ browser, page }) => {
	await freshMember(browser, page);
	await hydrated(page, '/intake');
	const answer = await hold(page, '/intake');
	await page.getByRole('button', { name: '+250 ml' }).click();
	await answer.asked;
	await page.getByRole('link', { name: 'Home', exact: true }).first().click();
	await expect(page.getByRole('heading', { level: 1, name: 'Home' })).toBeVisible();
	answer.release();
	await expect(page.getByText('Water added')).toBeVisible();
	await expect(page).toHaveURL('/');
	await expect(page.getByText('Water 250 ml', { exact: true }).first()).toBeVisible();
});

test('a sheet closed before its save is answered stays closed, and the page under it stays', async ({
	browser,
	page
}) => {
	await freshMember(browser, page);
	await hydrated(page, '/');
	const answer = await hold(page, '/weight/new');
	await page.getByRole('link', { name: 'Add weight' }).click();
	const sheet = page.getByRole('dialog', { name: 'Add weight' });
	await sheet.getByLabel('Weight (kg)').fill('80');
	await sheet.getByRole('button', { name: 'Save' }).click();
	await answer.asked;
	await sheet.getByRole('button', { name: 'Cancel' }).click();
	await expect(sheet).toBeHidden();
	answer.release();
	await expect(page.getByText('Weight added')).toBeVisible();
	await expect(page).toHaveURL('/');
	await expect(page.getByRole('link', { name: /Weight · 80 kg$/ })).toBeVisible();
});

test('a refusal that comes after its sheet was closed is said, and moves nobody', async ({ browser, page }) => {
	await freshMember(browser, page);
	await hydrated(page, '/');
	const answer = await hold(page, '/weight/new');
	await page.getByRole('link', { name: 'Add weight' }).click();
	const sheet = page.getByRole('dialog', { name: 'Add weight' });
	await sheet.getByLabel('Weight (kg)').fill('80');
	await sheet.getByLabel('Date').fill('2099-01-01');
	await sheet.getByRole('button', { name: 'Save' }).click();
	await answer.asked;
	await sheet.getByRole('button', { name: 'Cancel' }).click();
	await expect(sheet).toBeHidden();
	answer.release();
	await expect(toasts(page)).toHaveText(/Couldn.t save\. The time can.t be in the future\./);
	await expect(page).toHaveURL('/');
});

test('what is typed while a save runs stays, in a sheet and on a page', async ({ browser, page }) => {
	await freshMember(browser, page);
	await hydrated(page, '/');
	const refused = await hold(page, '/weight/new');
	await page.getByRole('link', { name: 'Add weight' }).click();
	const sheet = page.getByRole('dialog', { name: 'Add weight' });
	await sheet.getByLabel('Weight (kg)').fill('4000');
	await sheet.getByLabel('Note').fill('before');
	await sheet.getByRole('button', { name: 'Save' }).click();
	await refused.asked;
	await sheet.getByLabel('Weight (kg)').fill('80.5');
	refused.release();
	await expect(sheet.getByLabel('Weight (kg)')).toHaveAttribute('aria-invalid', 'true');
	await expect(sheet.getByLabel('Weight (kg)')).toHaveValue('80.5');
	await expect(sheet.getByLabel('Note')).toHaveValue('before');

	await hydrated(page, '/profile');
	const saved = await hold(page, '/profile');
	await page.getByLabel('Display name').fill('Robin');
	await page.getByRole('button', { name: 'Save' }).click();
	await saved.asked;
	await page.getByLabel('Display name').fill('Robin B');
	saved.release();
	await expect(page.getByText('Saved', { exact: true })).toBeVisible();
	await expect(page.getByLabel('Display name')).toHaveValue('Robin B');
});
