import { expect, test, type Page } from '@playwright/test';
import { addMedication, freshMember, hydrated, madridDay } from './glp-setup';

// What a form's answer may do: one toast at a time, nobody moved, nothing typed since the submit lost. An answer is
// held back until the test lets it go.

/** Holds the answers to method requests of path until the returned function lets them go. */
async function hold(page: Page, path: string | RegExp, method = 'POST') {
	let release = () => {};
	const free = new Promise<void>((resolve) => (release = resolve));
	let sent = () => {};
	const asked = new Promise<void>((resolve) => (sent = resolve));
	await page.route(
		(url) => (typeof path === 'string' ? url.pathname === path : path.test(url.pathname)),
		async (route) => {
			if (route.request().method() !== method) return route.fallback();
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

const madridDate = (days: number) =>
	new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(madridDay(days));

test('a medication, an amount and a site chosen while a refused save runs are what the form shows and stores', async ({
	browser,
	page
}) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await addMedication(page, 'Mounjaro (tirzepatide, injection)', '2.5 mg');
	await hydrated(page, '/timeline');
	const sheet = page.getByRole('dialog', { name: 'Log dose' });
	const amount = sheet.getByLabel('Amount');
	const site = sheet.locator('[data-choice]');

	/** Opens the form, submits it with a date to come, makes the choices while that runs, and lets it be refused. */
	async function refusedMeanwhile(choices: () => Promise<void>) {
		await page.getByRole('link', { name: 'Log dose' }).first().click();
		await sheet.getByText('All sites as a list').click();
		await sheet.getByLabel('Date').fill('2099-01-01');
		const answer = await hold(page, '/doses/new');
		await sheet.getByRole('button', { name: 'Save' }).click();
		await answer.asked;
		await choices();
		answer.release();
		await expect(sheet.getByText('The time can’t be in the future').first()).toBeVisible();
		await page.unrouteAll();
	}
	async function stored(text: RegExp) {
		await sheet.getByLabel('Date').fill(madridDate(-1));
		await sheet.getByRole('button', { name: 'Save' }).click();
		await expect(sheet).toBeHidden();
		await expect(page.getByRole('link', { name: text })).toBeVisible();
	}

	// The amount follows the medication, the site comes from the list.
	await refusedMeanwhile(async () => {
		await sheet.getByRole('radio', { name: 'Mounjaro' }).check();
		await sheet.getByRole('radio', { name: 'Right thigh, not used yet' }).check();
	});
	await expect(sheet.getByRole('radio', { name: 'Mounjaro' })).toBeChecked();
	await expect(amount).toHaveValue('2.5');
	await expect(site).toHaveText('Right thigh · not used yet');
	await stored(/Dose · Mounjaro 2\.5 mg · Right thigh$/);

	// An amount typed after the medication stays, though it is the one that was sent; the site comes from the drawing.
	await refusedMeanwhile(async () => {
		await sheet.getByRole('radio', { name: 'Mounjaro' }).check();
		await amount.fill('0.25');
		await sheet.getByRole('button', { name: 'Left thigh, not used yet' }).click();
	});
	await expect(sheet.getByRole('radio', { name: 'Mounjaro' })).toBeChecked();
	await expect(amount).toHaveValue('0.25');
	await expect(site).toHaveText('Left thigh · not used yet');
	await stored(/Dose · Mounjaro 0\.25 mg · Left thigh$/);
});

test('what is chosen and typed before the script runs is what the form shows and stores', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await addMedication(page, 'Mounjaro (tirzepatide, injection)', '2.5 mg');
	const script = await hold(page, /_app\/immutable\/.*\.js$/, 'GET');
	await page.goto('/doses/new', { waitUntil: 'commit' });
	await page.getByRole('radio', { name: 'Mounjaro' }).check();
	await page.getByRole('radio', { name: 'Left thigh, not used yet' }).check();
	await page.getByLabel('Time').fill('00:00');
	await page.getByLabel('Note').fill('typed early');
	script.release();
	await expect(page.getByRole('button', { name: 'Left thigh, not used yet' })).toHaveAttribute('aria-pressed', 'true');
	await expect(page.locator('[data-choice]')).toHaveText('Left thigh · not used yet');
	await expect(page.getByRole('radio', { name: 'Mounjaro' })).toBeChecked();
	await expect(page.getByLabel('Amount')).toHaveValue('2.5');
	await expect(page.getByLabel('Note')).toHaveValue('typed early');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/timeline');
	await expect(page.getByRole('link', { name: /00:00\s+Dose · Mounjaro 2\.5 mg · Left thigh$/ })).toBeVisible();

	await page.unrouteAll();
	const again = await hold(page, /_app\/immutable\/.*\.js$/, 'GET');
	await page.goto('/profile', { waitUntil: 'commit' });
	await page.getByRole('radio', { name: 'lb', exact: true }).check();
	await page.getByLabel('Time zone').selectOption('Europe/Lisbon');
	again.release();
	await page.waitForLoadState('networkidle');
	await expect(page.getByRole('radio', { name: 'lb', exact: true })).toBeChecked();
	await expect(page.getByLabel('Time zone')).toHaveValue('Europe/Lisbon');
});
