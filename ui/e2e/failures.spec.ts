import { expect, test, type Page } from '@playwright/test';
import { fakePush } from './fake-push';
import { addMedication, createMember, freshMember, hydrated, signInMember } from './glp-setup';

// What a form of a page itself does when a save does not happen: the page and every value stay, an alert beside the
// button says why until the next press, and that one works.

const NOT_SAVED = "Couldn't save. Something went wrong on our side and this wasn't saved. Try again in a moment.";
const OFFLINE = "No connection. Try again when you're back online.";
const FAILED = 'Something went wrong on our side. Try again in a moment.';

/** Answers what is posted to path as an app whose API is down, until the returned function brings it back. */
async function down(page: Page, path: string) {
	const url = (u: URL) => u.pathname === path;
	await page.route(url, (route) =>
		route.request().method() === 'POST'
			? route.fulfill({ status: 503, json: { type: 'error', error: { status: 503, message: 'x' } } })
			: route.fallback()
	);
	return () => page.unroute(url);
}

/** Presses the button with the service down, then with it up again. */
async function failsThenSaves(page: Page, path: string, button: string, holds: () => Promise<void>) {
	const up = await down(page, path);
	const press = page.getByRole('button', { name: button, exact: true });
	await press.click();
	const alert = page.getByRole('alert');
	await expect(alert).toHaveText(NOT_SAVED);
	await expect(alert).toBeInViewport();
	await expect(page).toHaveURL(path);
	await holds();
	await up();
	await press.click();
	await expect(alert).toHaveCount(0);
}

test('Welcome keeps what was typed when the service fails', async ({ browser, page }) => {
	const who = await createMember(browser);
	await signInMember(page, who);
	await expect(page.getByRole('heading', { level: 1, name: 'Welcome to glpbuddy' })).toBeVisible();
	await page.waitForLoadState('networkidle');
	await page.getByLabel('Display name').fill('Sam');
	await page.getByLabel('Time zone').selectOption('Europe/Madrid');
	await failsThenSaves(page, '/', 'Start', () => expect(page.getByLabel('Display name')).toHaveValue('Sam'));
	await expect(page.getByRole('heading', { level: 1, name: 'Home' })).toBeVisible();
});

test('Profile, Injection sites and Your own names keep what was typed when the service fails', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');

	await hydrated(page, '/profile');
	await page.getByLabel('Display name').fill('Robin');
	await page.getByLabel('Protein (g)').fill('120');
	await failsThenSaves(page, '/profile', 'Save', async () => {
		await expect(page.getByLabel('Display name')).toHaveValue('Robin');
		await expect(page.getByLabel('Protein (g)')).toHaveValue('120');
	});
	await expect(page.getByText('Profile saved')).toBeVisible();

	await hydrated(page, '/sites');
	const thigh = page.getByRole('checkbox', { name: 'Left thigh' });
	await thigh.uncheck();
	await failsThenSaves(page, '/sites', 'Save', () => expect(thigh).not.toBeChecked());
	await expect(page.getByText('Sites saved')).toBeVisible();

	await hydrated(page, '/side-effects/names');
	const name = page.getByLabel('New name');
	await name.fill('Dry mouth');
	await failsThenSaves(page, '/side-effects/names', 'Add', () => expect(name).toHaveValue('Dry mouth'));
	await expect(page.getByRole('textbox', { name: 'Name: Dry mouth' })).toBeVisible();
	await expect(name).toHaveValue('');
});

test('a water button and Remove on Notifications say beside them that it did not work', async ({
	browser,
	context,
	page
}) => {
	await fakePush(context);
	await freshMember(browser, page);
	await hydrated(page, '/intake');
	await failsThenSaves(page, '/intake', '+250 ml', () =>
		expect(page.getByText('Water 0 ml', { exact: true })).toBeVisible()
	);
	await expect(page.getByText('Water 250 ml', { exact: true }).first()).toBeVisible();

	await hydrated(page, '/notifications');
	await page.getByRole('button', { name: 'Turn on reminders on this device' }).click();
	const devices = page.getByRole('region', { name: 'Your devices' });
	await expect(devices.getByRole('listitem')).toHaveCount(1);
	await failsThenSaves(page, '/notifications', 'Remove Chrome on Linux', () =>
		expect(devices.getByRole('listitem')).toHaveCount(1)
	);
	await expect(devices.getByRole('listitem')).toHaveCount(0);
});

test('a download that fails leaves its page and says why in its card', async ({ browser, context, page }) => {
	await freshMember(browser, page);
	const failed = (route: { fulfill: (r: object) => Promise<void> }) => route.fulfill({ status: 503, body: '<h1>503</h1>' });
	await hydrated(page, '/export');
	const card = (name: string) => page.getByRole('heading', { level: 2, name }).locator('xpath=../..');
	const pdf = card('A PDF for your care team');
	const data = card('All your data');
	await page.getByLabel('From', { exact: true }).fill('2026-01-01');
	await page.route('**/export/*', failed);
	await pdf.getByRole('button', { name: 'Download PDF' }).click();
	await expect(pdf.getByRole('alert')).toHaveText(FAILED);
	await expect(page.getByLabel('From', { exact: true })).toHaveValue('2026-01-01');
	await expect(data.getByRole('alert')).toHaveCount(0);
	await page.unroute('**/export/*');
	await context.setOffline(true);
	await data.getByRole('button', { name: 'Download my data' }).click();
	await expect(data.getByRole('alert')).toHaveText(OFFLINE);
	await context.setOffline(false);
	const [file] = await Promise.all([
		page.waitForEvent('download'),
		data.getByRole('button', { name: 'Download my data' }).click()
	]);
	expect(file.suggestedFilename()).toMatch(/\.json$/);
	await expect(data.getByRole('alert')).toHaveCount(0);
	await expect(page).toHaveURL('/export');

	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	for (const path of ['/doses/new', '/weight/new']) {
		await hydrated(page, path);
		if (path === '/weight/new') await page.getByLabel('Weight (kg)').fill('80');
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page).not.toHaveURL(path);
	}
	await hydrated(page, '/recap');
	await page.route('**/recap/pdf', failed);
	await page.getByRole('link', { name: 'Download as a one-page PDF' }).click();
	await expect(page.getByRole('alert')).toHaveText(FAILED);
	await expect(page).toHaveURL('/recap');
});

test('Undo takes water back, and gives a removed name back', async ({ browser, page }) => {
	await freshMember(browser, page);
	await hydrated(page, '/intake');
	await page.getByRole('button', { name: '+250 ml' }).click();
	await expect(page.getByText('Water 250 ml', { exact: true }).first()).toBeVisible();
	await page.getByRole('button', { name: 'Undo' }).click();
	await expect(page.getByText('Undone')).toBeVisible();
	await expect(page.getByText('Water 0 ml', { exact: true })).toBeVisible();
	await expect(page.getByText('Nothing logged today.')).toBeVisible();

	await hydrated(page, '/side-effects/names');
	await page.getByLabel('New name').fill('Dry mouth');
	await page.getByRole('button', { name: 'Add', exact: true }).click();
	const row = page.getByRole('textbox', { name: 'Name: Dry mouth' });
	await expect(row).toBeVisible();
	await page.getByRole('button', { name: 'Remove Dry mouth' }).click();
	await expect(row).toHaveCount(0);
	await page.getByRole('button', { name: 'Undo' }).click();
	await expect(row).toBeVisible();
});
