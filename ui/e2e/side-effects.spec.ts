import { expect, test, type Page } from '@playwright/test';
import { addMedication, brokenWords, freshMember, hydrated, madridDay } from './glp-setup';

/** The date days from today in Madrid, the zone freshMember's welcome picks, as a date field holds it. */
function madridDate(days: number) {
	return new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(madridDay(days));
}

/** Logs a dose of the only medication on its own page, days from today at 09:00 or the time given. */
async function doseOn(page: Page, amount: string, days: number, time = '09:00') {
	await hydrated(page, '/doses/new');
	await page.getByLabel('Amount').fill(amount);
	await page.getByLabel('Date').fill(madridDate(days));
	await page.getByLabel('Time').fill(time);
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/timeline');
}

const entries = (page: Page) => page.getByRole('heading', { level: 2, name: 'Entries' }).locator('xpath=../..');

/** Logs side effects on their own page (names ticked), now unless a date and time are given. */
async function logOwn(page: Page, names: string[], when?: { days: number; time: string }) {
	await hydrated(page, '/side-effects/new');
	for (const n of names) await page.getByRole('checkbox', { name: n, exact: true }).check();
	if (when) {
		await page.getByLabel('Date').fill(madridDate(when.days));
		await page.getByLabel('Time').fill(when.time);
	}
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/side-effects');
}

/** Adds an own name on the names page. */
async function addName(page: Page, name: string) {
	await page.getByLabel('New name').fill(name);
	await page.getByRole('button', { name: 'Add', exact: true }).click();
}

const SENTENCE =
	'glpbuddy records what you felt and when. It cannot tell what caused it. If something worries you, contact your care team.';

test('several effects saved at once are one entry each', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -4);
	await hydrated(page, '/side-effects');
	await page.getByRole('link', { name: 'Log side effect' }).first().click();
	const sheet = page.getByRole('dialog', { name: 'Log side effect' });
	await sheet.getByRole('checkbox', { name: 'Nausea', exact: true }).check();
	await sheet.getByRole('checkbox', { name: 'Fatigue', exact: true }).check();
	await sheet.getByRole('radio', { name: 'Mild' }).check();
	await sheet.getByLabel('Date').fill(madridDate(-2));
	await sheet.getByLabel('Time').fill('10:00');
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByText('Side effects logged').last()).toBeVisible();
	await expect(entries(page).getByRole('link')).toHaveCount(2);
	await expect(entries(page).getByRole('link', { name: /Nausea · mild · 2 days after a dose of Ozempic$/ })).toBeVisible();
	await expect(entries(page).getByRole('link', { name: /Fatigue · mild · 2 days after a dose of Ozempic$/ })).toBeVisible();
	await expect(page.getByText('Nausea 1 · Fatigue 1')).toBeVisible();
	await expect(page.getByText(SENTENCE)).toBeVisible();
	await expect(page.getByRole('link', { name: 'See them on the estimated level' })).toHaveAttribute(
		'href',
		'/level?range=1m&effects=1'
	);
});

test('on the day of the dose an entry says so; the next morning it is a day after', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -3);
	await logOwn(page, ['Nausea'], { days: -3, time: '10:00' });
	await logOwn(page, ['Fatigue'], { days: -2, time: '08:00' });
	await expect(entries(page).getByRole('link', { name: /Nausea · the same day as a dose of Ozempic$/ })).toBeVisible();
	await expect(entries(page).getByRole('link', { name: /Fatigue · 1 day after a dose of Ozempic$/ })).toBeVisible();
	await page.goto('/level?effects=1');
	await expect(page.getByText(/Nausea · the same day as a dose of Ozempic$/)).toBeVisible();
});

test('the days after a dose are days of the calendar, not periods of 24 hours', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -4, '23:30');
	await logOwn(page, ['Nausea'], { days: -3, time: '00:30' });
	await logOwn(page, ['Fatigue'], { days: -2, time: '09:00' });
	await logOwn(page, ['Headache'], { days: -2, time: '23:15' });
	const said = [/Nausea · 1 day after a dose/, /Fatigue · 2 days after a dose/, /Headache · 2 days after a dose/];
	for (const name of said) await expect(entries(page).getByRole('link', { name })).toBeVisible();
	await page.goto('/level?effects=1');
	for (const name of said) await expect(page.getByText(name)).toBeVisible();
});

test('an entry with no dose in the 7 days before has no dose part', async ({ browser, page }) => {
	await freshMember(browser, page);
	await hydrated(page, '/side-effects');
	await expect(page.getByText('No side effects logged yet.')).toBeVisible();
	await logOwn(page, ['Headache']);
	const row = entries(page).getByRole('link');
	await expect(row).toHaveCount(1);
	await expect(row).toHaveText(/ Headache$/);
	await expect(row).not.toContainText('after');
});

test('own names: add, rename, log, and a name with entries cannot be removed', async ({ browser, page }) => {
	await freshMember(browser, page);
	await hydrated(page, '/side-effects/names');
	await addName(page, 'Brain fog');
	await expect(page.getByText('Name added').last()).toBeVisible();
	await page.getByRole('textbox', { name: 'Name: Brain fog' }).fill('Foggy');
	await page.getByRole('button', { name: 'Rename Brain fog' }).click();
	await expect(page.getByText('Name renamed').last()).toBeVisible();
	await expect(page.getByRole('textbox', { name: 'Name: Foggy' })).toBeVisible();

	await logOwn(page, ['Foggy']);
	await expect(entries(page).getByRole('link', { name: / Foggy$/ })).toBeVisible();
	await page.goto('/side-effects/names');
	await page.getByRole('button', { name: 'Remove Foggy' }).click();
	await expect(page.getByText('You have entries with this name.')).toBeVisible();

	await page.goto('/side-effects');
	await entries(page).getByRole('link', { name: / Foggy$/ }).click();
	const edit = page.getByRole('dialog', { name: 'Edit side effect' });
	await edit.getByText('Delete this side effect', { exact: true }).click();
	await edit.getByRole('button', { name: 'Yes, delete this side effect' }).click();
	await expect(edit).toBeHidden();
	await page.goto('/side-effects/names');
	await page.getByRole('button', { name: 'Remove Foggy' }).click();
	await expect(page.getByText('Name removed').last()).toBeVisible();
	await expect(page.getByRole('textbox', { name: 'Name: Foggy' })).toHaveCount(0);

	await addName(page, 'foggy');
	await expect(page.getByRole('textbox', { name: 'Name: foggy' })).toBeVisible();
	await addName(page, 'FOGGY ');
	await expect(page.getByText('You already have this name.')).toBeVisible();
});

test('own names: one removed on another device is called a name, and the list is read again', async ({
	browser,
	context,
	page
}) => {
	await freshMember(browser, page);
	await hydrated(page, '/side-effects/names');
	await addName(page, 'Brain fog');
	const field = page.getByRole('textbox', { name: 'Name: Brain fog' });
	await expect(field).toBeVisible();
	const other = await context.newPage();
	await hydrated(other, '/side-effects/names');
	await other.getByRole('button', { name: 'Remove Brain fog' }).click();
	await expect(other.getByText('Name removed').last()).toBeVisible();
	await field.fill('Foggy');
	await page.getByRole('button', { name: 'Rename Brain fog' }).click();
	// The newest toast; the one before it may still be leaving.
	await expect(page.locator('[data-sonner-toast]').first()).toHaveText(
		/^\s*This name was removed on another device, so it can’t be saved\.\s*$/
	);
	await expect(field).toHaveCount(0);
});

test('own names: none yet is said, and an added name leaves the field ready for the next', async ({ browser, page }) => {
	await freshMember(browser, page);
	await hydrated(page, '/side-effects/names');
	await expect(page.getByText('No names of your own yet.')).toBeVisible();
	const field = page.getByLabel('New name');
	await addName(page, 'Dry mouth');
	await expect(page.getByRole('textbox', { name: 'Name: Dry mouth' })).toBeVisible();
	await expect(page.getByText('No names of your own yet.')).toHaveCount(0);
	await expect(field).toHaveValue('');
	await expect(field).toBeFocused();

	// What is typed while a name is being added belongs to the next one.
	let release = () => {};
	const free = new Promise<void>((resolve) => (release = resolve));
	await page.route('**/side-effects/names?/add*', async (route) => {
		const response = await route.fetch();
		await free;
		await route.fulfill({ response });
	});
	const asked = page.waitForRequest('**/side-effects/names?/add*');
	await addName(page, 'Restless');
	await asked;
	await field.fill('Cold ha');
	release();
	await expect(page.getByRole('textbox', { name: 'Name: Restless' })).toBeVisible();
	await expect(field).toHaveValue('Cold ha');

	await page.setViewportSize({ width: 390, height: 844 });
	const left = async (name: string) =>
		(await page.getByRole('button', { name, exact: true }).boundingBox())?.x ?? -1;
	const name = page.getByRole('textbox', { name: 'Name: Dry mouth' });
	expect(await left('Remove Dry mouth')).toBe((await name.boundingBox())?.x);
	expect(await left('Remove Restless')).toBe(await left('Remove Dry mouth'));
});

test('thirty own names disable Add with the reason', async ({ browser, page }) => {
	test.setTimeout(180_000);
	await freshMember(browser, page);
	await hydrated(page, '/side-effects/names');
	for (let i = 1; i <= 30; i++) {
		await addName(page, `Own ${i}`);
		await expect(page.getByRole('textbox', { name: /^Name: Own / })).toHaveCount(i);
	}
	await expect(page.getByRole('button', { name: 'Add', exact: true })).toBeDisabled();
	await expect(page.getByText('You can have up to 30 names of your own.')).toBeVisible();
});

test('the counts stand beside "By effect", and under it where their words would break', async ({ browser, page }) => {
	await freshMember(browser, page);
	await logOwn(page, ['Nausea', 'Constipation']);
	const label = page.getByText('By effect', { exact: true });
	const counts = page.getByRole('main').locator('dd');
	for (const [width, size, stands] of [[320, 100, 'beside'], [390, 100, 'beside'], [1280, 100, 'beside'], [360, 200, 'under']] as const) {
		expect.soft(await brokenWords(page, counts, width, size), `${width} px, ${size} %`).toEqual([]);
		const [l, c] = [(await label.boundingBox())!, (await counts.boundingBox())!];
		expect.soft(c.x > l.x ? 'beside' : c.y >= l.y + l.height ? 'under' : 'over', `${width} px, ${size} %`).toBe(stands);
	}
});

test('severity is optional and can be cleared', async ({ browser, page }) => {
	await freshMember(browser, page);
	await hydrated(page, '/side-effects/new');
	await expect(page.getByRole('radio', { name: 'Not sure' })).toBeChecked();
	await page.getByRole('checkbox', { name: 'Nausea', exact: true }).check();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/side-effects');
	await expect(entries(page).getByRole('link', { name: / Nausea$/ })).toBeVisible();

	await hydrated(page, '/side-effects/new');
	await page.getByRole('checkbox', { name: 'Fatigue', exact: true }).check();
	await page.getByRole('radio', { name: 'Mild' }).check();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(entries(page).getByRole('link', { name: / Fatigue · mild$/ })).toBeVisible();

	await hydrated(page, '/side-effects');
	await entries(page).getByRole('link', { name: / Fatigue · mild$/ }).click();
	const edit = page.getByRole('dialog', { name: 'Edit side effect' });
	await expect(edit.getByRole('radio', { name: 'Mild' })).toBeChecked();
	await edit.getByRole('radio', { name: 'Not sure' }).check();
	await edit.getByRole('button', { name: 'Save' }).click();
	await expect(edit).toBeHidden();
	await expect(entries(page).getByRole('link', { name: / Fatigue$/ })).toBeVisible();
});

test('edit and delete a side effect', async ({ browser, page }) => {
	await freshMember(browser, page);
	await logOwn(page, ['Nausea']);
	await hydrated(page, '/side-effects');
	await entries(page).getByRole('link', { name: / Nausea$/ }).click();
	const edit = page.getByRole('dialog', { name: 'Edit side effect' });
	await edit.getByLabel('What did you feel?').selectOption({ label: 'Bloating' });
	await edit.getByRole('radio', { name: 'Severe' }).check();
	await edit.getByRole('button', { name: 'Save' }).click();
	await expect(edit).toBeHidden();
	await expect(page.getByText('Side effect saved').last()).toBeVisible();
	await expect(entries(page).getByRole('link', { name: / Bloating · severe$/ })).toBeVisible();

	await entries(page).getByRole('link', { name: / Bloating · severe$/ }).click();
	await edit.getByText('Delete this side effect', { exact: true }).click();
	await expect(edit.getByText('The side effect is removed from your record.')).toBeVisible();
	await edit.getByRole('button', { name: 'Yes, delete this side effect' }).click();
	await expect(edit).toBeHidden();
	await expect(page.getByText('Side effect deleted').last()).toBeVisible();
	await expect(page.getByText('No side effects logged yet.')).toBeVisible();
});

test('the timeline and Home show side effects', async ({ browser, page }) => {
	await freshMember(browser, page);
	await logOwn(page, ['Nausea']);
	await hydrated(page, '/side-effects/new');
	await page.getByRole('checkbox', { name: 'Nausea', exact: true }).check();
	await page.getByRole('radio', { name: 'Mild' }).check();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/side-effects');

	await hydrated(page, '/');
	await expect(page.getByRole('link', { name: /Side effect · Nausea · mild/ })).toBeVisible();

	await hydrated(page, '/timeline');
	await page.getByRole('link', { name: /Side effect · Nausea · mild/ }).click();
	const edit = page.getByRole('dialog', { name: 'Edit side effect' });
	await expect(edit.getByLabel('What did you feel?')).toHaveValue('nausea');
	await page.keyboard.press('Escape');
	await expect(edit).toBeHidden();
	await page.getByRole('checkbox', { name: 'Side effects' }).uncheck();
	await expect(page.getByRole('link', { name: /Side effect · / })).toHaveCount(0);
	await expect(page.getByText('Nothing in this range')).toBeVisible();
});

test('the range links and an empty range', async ({ browser, page }) => {
	await freshMember(browser, page);
	await logOwn(page, ['Nausea'], { days: -60, time: '10:00' });
	await expect(page.getByText('No side effects in this range.')).toBeVisible();
	await expect(page.getByRole('link', { name: 'Last 30 days' })).toHaveAttribute('aria-current', 'page');
	await page.getByRole('link', { name: 'All' }).click();
	await expect(entries(page).getByRole('link')).toHaveCount(1);
	await expect(page.getByRole('link', { name: 'See them on the estimated level' })).toHaveAttribute(
		'href',
		'/level?range=all&effects=1'
	);
});

test.describe('without JavaScript', () => {
	test.use({ javaScriptEnabled: false });
	test('the log form is its own page and refuses nothing ticked', async ({ browser, page }) => {
		await freshMember(browser, page);
		await hydrated(page, '/side-effects/new');
		await expect(page.getByRole('heading', { level: 1, name: 'Log side effect' })).toBeVisible();
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page.getByText('Choose what you felt').first()).toBeVisible();
		await page.getByRole('checkbox', { name: 'Dizziness', exact: true }).check();
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page).toHaveURL('/side-effects');
		await expect(entries(page).getByRole('link', { name: / Dizziness$/ })).toBeVisible();
	});
});
