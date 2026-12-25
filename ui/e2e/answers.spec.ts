import { expect, test, type Browser, type Page } from '@playwright/test';
import { sessionCookie } from './env';
import { addMedication, createMember, freshMember, hydrated, madridDay, signInMember, welcome } from './glp-setup';

// What a form's answer may do: one toast at a time, nobody moved, nothing typed since the submit lost. An answer is
// held back until the test lets it go.

/** Holds the answers to method requests of path until the returned function lets them go. */
async function hold(page: Page, path: string | RegExp | ((url: URL) => boolean), method = 'POST') {
	let release = () => {};
	const free = new Promise<void>((resolve) => (release = resolve));
	let sent = () => {};
	const asked = new Promise<void>((resolve) => (sent = resolve));
	await page.route(
		typeof path === 'function' ? path : (url) => (typeof path === 'string' ? url.pathname === path : path.test(url.pathname)),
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
	await expect(page.getByText('Profile saved')).toBeVisible();
	await expect(page.getByLabel('Display name')).toHaveValue('Robin B');
});

test('a number typed in the old unit while a save changes the unit is not read in the new one', async ({
	browser,
	page
}) => {
	await freshMember(browser, page);
	await hydrated(page, '/profile');
	await page.getByLabel('Goal weight (kg)').fill('80');
	await page.getByLabel('Water (ml)').fill('2000');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByText('Profile saved')).toBeVisible();

	await hydrated(page, '/profile');
	await page.getByRole('radio', { name: 'lb', exact: true }).check();
	await page.getByRole('radio', { name: 'US fl oz' }).check();
	await page.getByRole('radio', { name: 'ft and in' }).check();
	const answer = await hold(page, '/profile');
	await page.getByRole('button', { name: 'Save' }).click();
	await answer.asked;
	await page.getByLabel('Goal weight (kg)').fill('78');
	await page.getByLabel('Water (ml)').fill('1900');
	await page.getByRole('radio', { name: 'cm', exact: true }).check();
	answer.release();
	await expect(page.getByLabel('Goal weight (lb)')).toBeVisible();
	// The unit chosen meanwhile is given back, after the numbers.
	await expect(page.getByRole('radio', { name: 'cm', exact: true })).toBeChecked();
	await expect(page.getByLabel('Goal weight (lb)')).toHaveValue('176.37');
	await expect(page.getByLabel('Water (US fl oz)')).toHaveValue('67.63');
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

test('a text marked before the script runs is typed over after it, not added to', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	const script = await hold(page, /_app\/immutable\/.*\.js$/, 'GET');
	await page.goto('/doses/new', { waitUntil: 'commit' });
	const amount = page.getByLabel('Amount');
	await expect(amount).toHaveValue('0.25');
	await amount.press('ControlOrMeta+a');
	script.release();
	await expect(page.getByRole('button', { name: 'Left thigh, not used yet' })).toBeVisible();
	await page.keyboard.type('0.5');
	await expect(amount).toHaveValue('0.5');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/timeline');
	await expect(page.getByRole('link', { name: /Dose · Ozempic 0\.5 mg/ })).toBeVisible();
});

test('a medication chosen before its page was left is there on Back, with its own amount', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await addMedication(page, 'Mounjaro (tirzepatide, injection)', '2.5 mg');
	await hydrated(page, '/doses/new');
	await page.getByRole('radio', { name: 'Mounjaro' }).check();
	await page.getByRole('button', { name: 'Left thigh, not used yet' }).click();
	await page.getByLabel('Note').fill('typed before');
	await page.goto('/weight');
	await page.goBack();
	await expect(page.getByLabel('Note')).toHaveValue('typed before');
	await expect(page.locator('[data-choice]')).toHaveText('Left thigh · not used yet');
	await expect(page.getByRole('radio', { name: 'Mounjaro' })).toBeChecked();
	// The browser gives back no field with autocomplete="off": the amount is served as the first medication’s.
	await expect(page.getByLabel('Amount')).toHaveValue('2.5');
});

test('a site chosen before a pill is still there when the injection is chosen again; the pill stores none', async ({
	browser,
	page
}) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await addMedication(page, 'Rybelsus (semaglutide, pill)', '3 mg');
	await hydrated(page, '/timeline');
	await page.getByRole('link', { name: 'Log dose' }).first().click();
	const sheet = page.getByRole('dialog', { name: 'Log dose' });
	await sheet.getByRole('button', { name: 'Left thigh, not used yet' }).click();
	await sheet.getByRole('radio', { name: 'Rybelsus' }).check();
	await sheet.getByLabel('Date').fill('2099-01-01');
	const answer = await hold(page, '/doses/new');
	await sheet.getByRole('button', { name: 'Save' }).click();
	await answer.asked;
	await sheet.getByRole('radio', { name: 'Ozempic' }).check();
	answer.release();
	await expect(sheet.getByText('The time can’t be in the future').first()).toBeVisible();
	await expect(sheet.getByRole('radio', { name: 'Ozempic' })).toBeChecked();
	await expect(sheet.locator('[data-choice]')).toHaveText('Left thigh · not used yet');

	await sheet.getByRole('radio', { name: 'Rybelsus' }).check();
	await sheet.getByLabel('Date').fill(madridDate(-1));
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByRole('link', { name: /Dose · Rybelsus 3 mg$/ })).toBeVisible();
});

test('a sheet opened while the page under it is loaded again leaves nothing out once it closes', async ({
	browser,
	page
}) => {
	await freshMember(browser, page);
	await hydrated(page, '/weight');
	const load = await hold(page, '/weight/__data.json', 'GET');
	await page.getByRole('link', { name: 'Add weight' }).first().click();
	const sheet = page.getByRole('dialog', { name: 'Add weight' });
	await sheet.getByLabel('Weight (kg)').fill('80');
	await sheet.getByRole('button', { name: 'Save' }).click();
	await load.asked;
	await page.getByRole('link', { name: 'Add weight' }).first().click();
	await expect(sheet).toBeVisible();
	load.release();
	await expect(page.getByText('Weight added')).toBeVisible();
	await sheet.getByRole('button', { name: 'Cancel' }).click();
	await expect(page.getByRole('link', { name: /80 kg$/ })).toBeVisible();

	// The same for a form of the page itself.
	await hydrated(page, '/intake');
	const water = await hold(page, '/intake/__data.json', 'GET');
	await page.getByRole('button', { name: '+250 ml' }).click();
	await water.asked;
	await page.getByRole('link', { name: 'Add protein' }).click();
	const intake = page.getByRole('dialog', { name: 'Add protein' });
	await expect(intake).toBeVisible();
	water.release();
	await expect(page.getByText('Water added')).toBeVisible();
	await intake.getByRole('button', { name: 'Cancel' }).click();
	await expect(page.getByText('Water 250 ml', { exact: true }).first()).toBeVisible();
});

test('Log dose opened again at once knows the dose just logged, while the page under it still waits for its data', async ({
	browser,
	page
}) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await hydrated(page, '/');
	const link = page.getByRole('link', { name: 'Log dose Ozempic' });
	const sheet = page.getByRole('dialog', { name: 'Log dose' });
	const save = () => sheet.getByRole('button', { name: 'Save' }).click();
	await link.click();
	await sheet.getByLabel('Date').fill(new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(madridDay(-1)));
	// The second sheet stops SvelteKit's own load of the page, which so stays owed.
	const load = await hold(
		page,
		(url) => url.pathname === '/__data.json' && url.searchParams.has('x-sveltekit-invalidated'),
		'GET'
	);
	await save();
	await load.asked;
	await expect(sheet).toBeHidden();
	await link.click();
	await expect(sheet.getByText(/^Last dose yesterday/)).toBeVisible();
	load.release();
	const data = await hold(page, '/__data.json', 'GET');
	await save();
	await data.asked;
	await expect(sheet).toBeHidden();
	await link.click();
	await expect(sheet.getByText(/^Last dose today/)).toBeVisible();
	data.release();
});

test('a late answer leaves a sheet opened meanwhile as it is, its refusal and its fields', async ({ browser, page }) => {
	await freshMember(browser, page);
	await hydrated(page, '/');
	const answer = await hold(page, '/weight/new');
	await page.getByRole('link', { name: 'Add weight' }).click();
	const weight = page.getByRole('dialog', { name: 'Add weight' });
	await weight.getByLabel('Weight (kg)').fill('80');
	await weight.getByRole('button', { name: 'Save' }).click();
	await answer.asked;
	await weight.getByRole('button', { name: 'Cancel' }).click();
	await expect(weight).toBeHidden();
	await page.getByRole('link', { name: 'Add protein' }).click();
	const protein = page.getByRole('dialog', { name: 'Add protein' });
	const amount = protein.getByLabel('Amount (g)');
	await amount.fill('1.5');
	await protein.getByLabel('Note').fill('lunch');
	await protein.getByRole('button', { name: 'Save' }).click();
	await expect(amount).toHaveAttribute('aria-invalid', 'true');
	answer.release();
	await expect(page.getByText('Weight added')).toBeVisible();
	await expect(amount).toHaveAttribute('aria-invalid', 'true');
	await expect(amount).toHaveValue('1.5');
	await expect(protein.getByLabel('Note')).toHaveValue('lunch');
	await protein.getByRole('button', { name: 'Cancel' }).click();
	await expect(page.getByRole('link', { name: /Weight · 80 kg$/ })).toBeVisible();
});

/** A fresh member whose next dose of Ozempic was due two days ago, so logging it now asks the late-dose question. */
async function twoDaysLate(browser: Browser, page: Page) {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await hydrated(page, '/medications');
	await page.getByRole('link', { name: 'Set a schedule Ozempic' }).click();
	const schedule = page.getByRole('dialog', { name: 'Schedule for Ozempic' });
	await schedule.getByLabel('Starting').fill(madridDate(-2));
	await schedule.getByRole('button', { name: 'Save' }).click();
	await expect(schedule).toBeHidden();
}

const QUESTION = /^\/doses\/[^/]+\/question\/__data\.json$/;

test('the question about a late dose does not take the place of a sheet opened while it is loaded', async ({
	browser,
	page
}) => {
	await twoDaysLate(browser, page);
	await hydrated(page, '/timeline');
	const load = await hold(page, QUESTION, 'GET');
	await page.getByRole('link', { name: 'Log dose' }).first().click();
	const sheet = page.getByRole('dialog', { name: 'Log dose' });
	await sheet.getByRole('button', { name: 'Save' }).click();
	await load.asked;
	await expect(page.getByText('Dose logged')).toBeVisible();
	await page.getByRole('link', { name: 'Log dose' }).first().click();
	await sheet.getByLabel('Note').fill('the next one');
	load.release();
	await page.waitForLoadState('networkidle');
	await expect(page.getByRole('dialog', { name: 'A question about a dose' })).toHaveCount(0);
	await expect(sheet.getByLabel('Note')).toHaveValue('the next one');
	await sheet.getByRole('button', { name: 'Cancel' }).click();
	await expect(page.getByRole('link', { name: /Dose · Ozempic 0\.25 mg/ })).toBeVisible();
	await hydrated(page, '/');
	await expect(page.getByRole('link', { name: 'Answer' })).toBeVisible();
});

test('the question about a late dose does not open over a page the person went on to', async ({ browser, page }) => {
	await twoDaysLate(browser, page);
	await hydrated(page, '/timeline');
	const load = await hold(page, QUESTION, 'GET');
	await page.getByRole('link', { name: 'Log dose' }).first().click();
	await page.getByRole('dialog', { name: 'Log dose' }).getByRole('button', { name: 'Save' }).click();
	await load.asked;
	await page.getByRole('link', { name: 'Weight', exact: true }).first().click();
	await expect(page.getByRole('heading', { level: 1, name: 'Weight' })).toBeVisible();
	load.release();
	await page.waitForLoadState('networkidle');
	await expect(page.getByRole('dialog')).toHaveCount(0);
	await expect(page).toHaveURL('/weight');
	await hydrated(page, '/');
	await expect(page.getByRole('link', { name: 'Answer' })).toBeVisible();
});

test('the question about a late dose does not wait for the page under it, which shows the dose once it closes', async ({
	browser,
	page
}) => {
	await twoDaysLate(browser, page);
	await hydrated(page, '/timeline');
	const load = await hold(page, '/timeline/__data.json', 'GET');
	await page.getByRole('link', { name: 'Log dose' }).first().click();
	await page.getByRole('dialog', { name: 'Log dose' }).getByRole('button', { name: 'Save' }).click();
	const question = page.getByRole('dialog', { name: 'A question about a dose' });
	await expect(question.getByRole('button', { name: 'Continue' })).toBeVisible();
	load.release();
	await question.getByRole('button', { name: 'Close' }).click();
	await expect(question).toBeHidden();
	await expect(page).toHaveURL('/timeline');
	await expect(page.getByRole('link', { name: /Dose · Ozempic 0\.25 mg/ })).toBeVisible();
});

test('a refusal that comes late says why, whatever form it is of', async ({ browser, page }) => {
	await freshMember(browser, page);
	await hydrated(page, '/profile');
	const maintenance = await hold(page, '/profile/maintenance');
	await page.getByRole('link', { name: 'Turn on…' }).click();
	const sheet = page.getByRole('dialog', { name: 'Turn on maintenance' });
	await sheet.getByRole('button', { name: 'Turn on' }).click();
	await maintenance.asked;
	await sheet.getByRole('button', { name: 'Cancel' }).click();
	await expect(sheet).toBeHidden();
	maintenance.release();
	await expect(toasts(page)).toHaveText(/^\s*Couldn’t save\. Enter a centre from 20 to 500 kg\s*$/);

	// Restore, with as many active medications as there may be.
	await addMedication(page, 'Mounjaro (tirzepatide, injection)', '2.5 mg');
	await hydrated(page, '/doses/new');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/timeline');
	await hydrated(page, '/medications');
	await page.getByRole('link', { name: 'Archive Mounjaro' }).click();
	const edit = page.getByRole('dialog', { name: 'Archive medication' });
	await edit.getByRole('button', { name: 'Archive', exact: true }).click();
	await expect(edit).toBeHidden();
	for (let i = 0; i < 8; i++) await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await hydrated(page, '/medications');
	const restore = await hold(page, '/medications');
	await page.getByText(/^Archived/).first().click();
	await page.getByRole('button', { name: /Restore/ }).click();
	await restore.asked;
	await page.getByRole('link', { name: 'Home', exact: true }).first().click();
	await expect(page.getByRole('heading', { level: 1, name: 'Home' })).toBeVisible();
	restore.release();
	await expect(toasts(page)).toHaveText(/^\s*Couldn’t save\. Archive one to add another\s*$/);
});

test('a page left open is loaded again when it is shown, or a sheet over it closes, on another day in its person’s zone', async ({
	browser,
	context,
	page
}) => {
	// 23:59 and 00:01 in Kiritimati, 14 hours ahead: one day in UTC, where the browser is.
	const evening = Date.parse(`${new Date().toISOString().slice(0, 10)}T09:59:00Z`);
	const minutes = (n: number) => page.clock.setFixedTime(evening + n * 60_000);
	const show = () =>
		page.evaluate(() => {
			for (const state of ['hidden', 'visible']) {
				Object.defineProperty(document, 'visibilityState', { value: state, configurable: true });
				document.dispatchEvent(new Event('visibilitychange'));
			}
		});
	const who = await createMember(browser);
	await signInMember(page, who);
	await welcome(page, 'Pacific/Kiritimati');
	const other = await context.newPage();
	/** Adds a weight on another device. */
	const add = async (kg: string) => {
		await hydrated(other, '/weight/new');
		await other.getByLabel('Weight (kg)').fill(kg);
		await other.getByRole('button', { name: 'Save' }).click();
		await expect(other).toHaveURL('/weight');
	};
	let loads = 0;
	// The kit asks for the data before it loads them; only SvelteKit's own load says what it needs.
	page.on('request', (r) => {
		const { pathname, searchParams } = new URL(r.url());
		loads += Number(pathname === '/weight/__data.json' && searchParams.has('x-sveltekit-invalidated'));
	});

	const sheet = page.getByRole('dialog', { name: 'Add weight' });
	const cancel = () => sheet.getByRole('button', { name: 'Cancel' }).click();

	await minutes(0);
	await hydrated(page, '/weight');
	await add('80');
	await show();
	await page.getByRole('link', { name: 'Add weight' }).first().click();
	await cancel();
	await expect(sheet).toBeHidden();
	await minutes(2);
	// Not context.setOffline: a browser on a machine without a network never hears "online".
	await page.route('**/weight/__data.json*', (route) => route.abort());
	const tried = page.waitForEvent('requestfailed', (r) => new URL(r.url()).pathname === '/weight/__data.json');
	await show();
	await tried;
	await expect(page.getByRole('heading', { level: 1, name: 'Weight' })).toBeVisible();
	expect(loads, 'the same day, or no connection').toBe(0);
	await page.unroute('**/weight/__data.json*');
	await page.evaluate(() => dispatchEvent(new Event('online')));
	await expect(page.getByRole('link', { name: /80 kg$/ })).toBeVisible();
	expect(loads).toBe(1);

	// Under an open sheet it waits, and what is typed there stays.
	await add('81');
	await page.getByRole('link', { name: 'Add weight' }).first().click();
	await sheet.getByLabel('Weight (kg)').fill('82');
	await minutes(24 * 60 + 2);
	await show();
	await expect(sheet.getByLabel('Weight (kg)')).toHaveValue('82');
	expect(loads).toBe(1);
	await cancel();
	await expect(page.getByRole('link', { name: /81 kg$/ })).toBeVisible();

	// In view all the time: the first sheet that closes on the new day loads it.
	await page.waitForLoadState('networkidle');
	await add('83');
	await minutes(2 * 24 * 60 + 2);
	await page.getByRole('link', { name: 'Add weight' }).first().click();
	await cancel();
	await expect(page.getByRole('link', { name: /83 kg$/ })).toBeVisible();
});

test('an entry deleted on another device: its row, its sheet and its delete say so, and the list is read again', async ({
	browser,
	context,
	page
}) => {
	await freshMember(browser, page);
	const row = (kg: string) => page.getByRole('link', { name: new RegExp(` ${kg} kg$`) });
	const add = async (kg: string) => {
		await hydrated(page, '/weight/new');
		await page.getByLabel('Weight (kg)').fill(kg);
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page).toHaveURL('/weight');
	};
	for (const kg of ['81', '82', '83', '84']) await add(kg);
	await hydrated(page, '/weight');
	const paths = new Map<string, string>();
	for (const kg of ['81', '82', '83', '84']) paths.set(kg, (await row(kg).getAttribute('href')) ?? '');
	const other = await context.newPage();
	const remove = async (kg: string) => {
		await hydrated(other, paths.get(kg) ?? '');
		await other.getByText('Delete this weight', { exact: true }).click();
		await other.getByRole('button', { name: 'Yes, delete this weight' }).click();
		await expect(other).toHaveURL('/weight');
	};
	const sheet = page.getByRole('dialog', { name: 'Edit weight' });

	await remove('81');
	await row('81').click();
	await expect(toasts(page)).toHaveText(/^\s*This entry was deleted on another device\.\s*$/);
	await expect(page).toHaveURL('/weight');
	await expect(row('81')).toHaveCount(0);
	await expect(row('82')).toBeVisible();

	await row('82').click();
	await sheet.getByLabel('Note').fill('typed');
	await remove('82');
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet.getByRole('alert')).toContainText('This entry was deleted on another device, so it can’t be saved.');
	await expect(sheet.getByLabel('Note')).toHaveValue('typed');
	await sheet.getByRole('button', { name: 'Cancel' }).click();
	await expect(row('82')).toHaveCount(0);

	await row('83').click();
	await sheet.getByText('Delete this weight', { exact: true }).click();
	await remove('83');
	await sheet.getByRole('button', { name: 'Yes, delete this weight' }).click();
	await expect(sheet.getByRole('alert')).toContainText(/This entry was deleted on another device\.\s*$/);
	await sheet.getByRole('button', { name: 'Cancel' }).click();
	await expect(row('83')).toHaveCount(0);

	// Its own page, with nothing under it.
	await hydrated(page, paths.get('84') ?? '');
	await remove('84');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByRole('alert')).toContainText('This entry was deleted on another device, so it can’t be saved.');
	expect((await page.goto(paths.get('84') ?? ''))?.status()).toBe(404);
});

test('a dose refused from Home stays in its sheet, over Home', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await hydrated(page, '/');
	await page.getByRole('link', { name: 'Log dose' }).click();
	const sheet = page.getByRole('dialog', { name: 'Log dose' });
	await sheet.getByLabel('Date').fill('2099-01-01');
	await sheet.getByLabel('Note').fill('typed');
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet.getByText('The time can’t be in the future').first()).toBeVisible();
	await expect(sheet.getByLabel('Note')).toHaveValue('typed');
	await expect(page.getByRole('heading', { level: 1, name: 'Home', includeHidden: true })).toBeAttached();
});

test('a dose saved after the session has ended is not announced as logged; the sheet stays', async ({
	browser,
	context,
	page
}) => {
	const who = await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await hydrated(page, '/');
	await page.getByRole('link', { name: 'Log dose' }).click();
	const sheet = page.getByRole('dialog', { name: 'Log dose' });
	await sheet.getByLabel('Note').fill('typed');
	await context.clearCookies({ name: sessionCookie });
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet.getByRole('alert')).toHaveText(
		/Couldn’t save\. You’ve been signed out, so this wasn’t saved\. Sign in, then save again\./
	);
	await expect(sheet.getByRole('link', { name: 'Sign in' })).toHaveAttribute('target', '_blank');
	await expect(toasts(page)).toHaveCount(0);
	await expect(sheet.getByLabel('Note')).toHaveValue('typed');

	// The same person signs in again in another tab: the next Save goes through.
	const tab = await context.newPage();
	await signInMember(tab, who);
	await expect(tab.getByRole('heading', { level: 1, name: 'Home' })).toBeVisible();
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByText('Dose logged')).toBeVisible();
});

test('a dose is not saved for somebody else who has signed in on this device', async ({ browser, context, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await hydrated(page, '/');
	await page.getByRole('link', { name: 'Log dose' }).click();
	const sheet = page.getByRole('dialog', { name: 'Log dose' });
	const tab = await context.newPage();
	const other = await createMember(browser);
	await context.clearCookies({ name: sessionCookie });
	await signInMember(tab, other);
	await welcome(tab);
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet.getByRole('alert')).toHaveText(/Someone else is signed in on this device\./);
	await expect(sheet.getByRole('button', { name: 'Reload' })).toBeVisible();
	await expect(toasts(page)).toHaveCount(0);
	await hydrated(tab, '/timeline');
	await expect(tab.getByText('Nothing logged yet')).toBeVisible();
});
