import { expect, test, type Page } from '@playwright/test';
import { dayLabel } from '@hom3lab/tenant-kit-ui/dates';
import { freshMember, hydrated, madridDay } from './glp-setup';

/** Today's date as Profile writes it in Madrid, the zone freshMember's welcome picks. */
const madridToday = () => dayLabel(Date.now(), Date.now(), 'Europe/Madrid');

/** Saves the profile form and waits for its answer. */
async function save(page: Page) {
	const button = page.getByRole('button', { name: 'Save', exact: true });
	await button.click();
	// The toast of the save before may still stand.
	await expect(button).not.toHaveAttribute('aria-busy', 'true');
	await expect(page.getByText('Profile saved').last()).toBeVisible();
}

/** Sets the weight unit and a goal on Profile, as typed in that unit. */
async function setGoal(page: Page, unit: 'kg' | 'lb' | 'st and lb', label: string, goal: string) {
	await page.goto('/profile');
	await page.getByRole('radio', { name: unit, exact: true }).check();
	await save(page);
	await page.getByLabel(label).fill(goal);
	await save(page);
}

/** The date days from today in Madrid, as a date field holds it. */
const madridDate = (days: number) =>
	new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(madridDay(days));

/** Logs a weight in unit on its own page, days from today (at most -1, so it is never in the future) at time. */
async function weigh(page: Page, value: string, days: number, time = '08:00', unit: 'kg' | 'lb' = 'kg') {
	await hydrated(page, '/weight/new');
	await page.getByLabel(`Weight (${unit})`).fill(value);
	await page.getByLabel('Date').fill(madridDate(days));
	await page.getByLabel('Time').fill(time);
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/weight');
}

/** Goal 80 kg, three weights and a band of 78 to 82 kg turned on. */
async function inMaintenance(page: Page) {
	await setGoal(page, 'kg', 'Goal weight (kg)', '80');
	await weigh(page, '81', -3);
	await weigh(page, '80.5', -2);
	await weigh(page, '81', -1);
	await hydrated(page, '/profile');
	await group(page).getByRole('link', { name: 'Turn on…' }).click();
	const sheet = page.getByRole('dialog', { name: 'Turn on maintenance' });
	await sheet.getByRole('button', { name: 'Turn on' }).click();
	await expect(sheet).toBeHidden();
}

const group = (page: Page) => page.getByRole('group', { name: 'Maintenance' });

test('turning maintenance on and off in Profile', async ({ browser, page }) => {
	await freshMember(browser, page);
	await setGoal(page, 'kg', 'Goal weight (kg)', '80');
	await hydrated(page, '/profile');
	await expect(group(page).getByText('Off', { exact: true })).toBeVisible();
	await group(page).getByRole('link', { name: 'Turn on…' }).click();
	const sheet = page.getByRole('dialog', { name: 'Turn on maintenance' });
	await expect(sheet.getByLabel('Centre (kg)')).toHaveValue('80');
	await expect(sheet.getByLabel('Half-width (kg)')).toHaveValue('2');
	await expect(sheet.getByText('The band runs this far above and below the centre.')).toBeVisible();
	await expect(
		sheet.getByText(
			'The weight chart will show a band instead of the distance to your goal. Nothing about your medications or reminders changes.'
		)
	).toBeVisible();
	await sheet.getByRole('button', { name: 'Turn on' }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByText('Maintenance on').last()).toBeVisible();
	await expect(group(page).getByText(`On since ${madridToday()}. Band 78 kg to 82 kg.`)).toBeVisible();

	await group(page).getByRole('link', { name: 'Edit' }).click();
	const edit = page.getByRole('dialog', { name: 'Edit maintenance' });
	await edit.getByLabel('Half-width (kg)').fill('3');
	await edit.getByRole('button', { name: 'Save' }).click();
	await expect(edit).toBeHidden();
	await expect(page.getByText('Maintenance saved').last()).toBeVisible();
	await expect(group(page).getByText(`On since ${madridToday()}. Band 77 kg to 83 kg.`)).toBeVisible();

	await group(page).getByRole('link', { name: 'Turn off' }).click();
	const off = page.getByRole('dialog', { name: 'Turn off maintenance' });
	await expect(off.getByText('The weight chart will show the distance to your goal again. The band is not kept.')).toBeVisible();
	await off.getByRole('button', { name: 'Turn off' }).click();
	await expect(off).toBeHidden();
	await expect(page.getByText('Maintenance off').last()).toBeVisible();
	await expect(group(page).getByText('Off', { exact: true })).toBeVisible();
});

test('pounds default to 5 lb', async ({ browser, page }) => {
	await freshMember(browser, page);
	await setGoal(page, 'lb', 'Goal weight (lb)', '150');
	await hydrated(page, '/profile');
	await group(page).getByRole('link', { name: 'Turn on…' }).click();
	const sheet = page.getByRole('dialog', { name: 'Turn on maintenance' });
	await expect(sheet.getByLabel('Centre (lb)')).toHaveValue('150');
	await expect(sheet.getByLabel('Half-width (lb)')).toHaveValue('5');
	await sheet.getByRole('button', { name: 'Turn on' }).click();
	await expect(sheet).toBeHidden();
	await expect(group(page).getByText('Band 145 lb to 155 lb.')).toBeVisible();

	await page.goto('/profile');
	await page.getByRole('radio', { name: 'st and lb', exact: true }).check();
	await save(page);
	await hydrated(page, '/profile');
	await group(page).getByRole('link', { name: 'Edit' }).click();
	await expect(page.getByRole('dialog', { name: 'Edit maintenance' }).getByLabel('Half-width (lb)')).toHaveValue('5');
});

test('saving the profile keeps maintenance', async ({ browser, page }) => {
	await freshMember(browser, page);
	await setGoal(page, 'lb', 'Goal weight (lb)', '150');
	await hydrated(page, '/profile');
	await group(page).getByRole('link', { name: 'Turn on…' }).click();
	const sheet = page.getByRole('dialog', { name: 'Turn on maintenance' });
	await sheet.getByRole('button', { name: 'Turn on' }).click();
	await expect(sheet).toBeHidden();
	// The day it was turned on, as each zone writes it: Mexico may still be in the year before.
	const since = new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format();
	const text = (zone: string) => `On since ${dayLabel(since, Date.now(), zone)}. Band 145 lb to 155 lb.`;
	await expect(group(page).getByText(text('Europe/Madrid'))).toBeVisible();

	await page.goto('/profile');
	await page.getByLabel('Time zone').selectOption('America/Mexico_City');
	await save(page);
	await expect(group(page).getByText(text('America/Mexico_City'))).toBeVisible();

	await page.getByRole('radio', { name: 'kg', exact: true }).check();
	await save(page);
	await page.getByRole('radio', { name: 'lb', exact: true }).check();
	await save(page);
	await expect(group(page).getByText(text('America/Mexico_City'))).toBeVisible();
	// The band is still typed in pounds: the sheet's kept values say so.
	await hydrated(page, '/profile');
	await group(page).getByRole('link', { name: 'Edit' }).click();
	const edit = page.getByRole('dialog', { name: 'Edit maintenance' });
	await expect(edit.locator('input[name="centre_kept_unit"]')).toHaveValue('lb');
	await expect(edit.locator('input[name="half_kept_unit"]')).toHaveValue('lb');
	await expect(edit.locator('input[name="centre_kept_value"]')).toHaveValue('15000');
	await expect(edit.locator('input[name="half_kept_value"]')).toHaveValue('500');
	await page.goto('/profile');
	await expect(group(page).getByText(text('America/Mexico_City'))).toBeVisible();
});

test('refusals', async ({ browser, page }) => {
	await freshMember(browser, page);
	await hydrated(page, '/profile');
	await group(page).getByRole('link', { name: 'Turn on…' }).click();
	const sheet = page.getByRole('dialog', { name: 'Turn on maintenance' });
	await expect(sheet.getByLabel('Centre (kg)')).toHaveValue('');
	await sheet.getByRole('button', { name: 'Turn on' }).click();
	await expect(sheet.getByText('Enter a centre from 20 to 500 kg').first()).toBeVisible();
	await sheet.getByLabel('Centre (kg)').fill('80');
	await sheet.getByLabel('Half-width (kg)').fill('25');
	await sheet.getByRole('button', { name: 'Turn on' }).click();
	await expect(sheet.getByText('Enter a half-width from 0.1 to 20 kg').first()).toBeVisible();
	await expect(sheet.getByLabel('Centre (kg)')).toHaveValue('80');
});

test('the weight page in maintenance', async ({ browser, page }) => {
	await freshMember(browser, page);
	await inMaintenance(page);
	await page.goto('/weight');
	const legend = page.getByRole('list', { name: 'Legend' });
	await expect(legend.getByText('Band 78 kg to 82 kg')).toBeVisible();
	await expect(page.getByText('Goal 80 kg')).toHaveCount(0);
	const summary = page.locator('#weight-summary');
	await expect(summary.getByText('Maintenance', { exact: true })).toBeVisible();
	await expect(summary.getByText('Inside the band 78 kg to 82 kg')).toBeVisible();
	await expect(page.getByText('to your goal of')).toHaveCount(0);
	await expect(summary.getByText('In this range')).toBeVisible();
	await expect(summary.getByText('per week')).toHaveCount(0);

	await weigh(page, '83', -1, '23:00');
	await page.goto('/weight');
	await expect(summary.getByText('Above the band by 1 kg')).toBeVisible();

	await weigh(page, '82.01', -1, '23:30');
	await page.goto('/weight');
	await expect(summary.getByText('Above the band by 0.01 kg')).toBeVisible();
});

test('a weight just below a band in pounds', async ({ browser, page }) => {
	await freshMember(browser, page);
	await setGoal(page, 'lb', 'Goal weight (lb)', '150');
	await hydrated(page, '/profile');
	await group(page).getByRole('link', { name: 'Turn on…' }).click();
	const sheet = page.getByRole('dialog', { name: 'Turn on maintenance' });
	await sheet.getByRole('button', { name: 'Turn on' }).click();
	await expect(sheet).toBeHidden();
	await weigh(page, '144.99', -1, '08:00', 'lb');
	await page.goto('/weight');
	await expect(page.locator('#weight-summary').getByText('Below the band by 0.01 lb')).toBeVisible();
});

test('a distance of a few grams shown in kg is never 0', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/profile');
	await page.getByRole('radio', { name: 'lb', exact: true }).check();
	await save(page);
	// 179.99 lb is 81642 g: 2 g above a band of 80 ± 1.64 kg.
	await weigh(page, '179.99', -1, '08:00', 'lb');
	await page.goto('/profile');
	await page.getByRole('radio', { name: 'kg', exact: true }).check();
	await save(page);
	await hydrated(page, '/profile');
	await group(page).getByRole('link', { name: 'Turn on…' }).click();
	const sheet = page.getByRole('dialog', { name: 'Turn on maintenance' });
	await sheet.getByLabel('Centre (kg)').fill('80');
	await sheet.getByLabel('Half-width (kg)').fill('1.64');
	await sheet.getByRole('button', { name: 'Turn on' }).click();
	await expect(sheet).toBeHidden();
	await page.goto('/weight');
	await expect(page.locator('#weight-summary').getByText('Above the band by 0.01 kg')).toBeVisible();
});

test('Home in maintenance', async ({ browser, page }) => {
	await freshMember(browser, page);
	await inMaintenance(page);
	await page.goto('/');
	const row = page.getByRole('heading', { level: 2, name: 'Weight' }).locator('xpath=../..');
	await expect(row.getByText('81 kg · inside the band 78 kg to 82 kg')).toBeVisible();
	await expect(row.getByText('since you started')).toHaveCount(0);

	await page.goto('/profile/maintenance/off');
	await page.getByRole('button', { name: 'Turn off' }).click();
	await expect(page).toHaveURL('/profile');
	await page.goto('/');
	await expect(row.getByText(`81 kg · ${dayLabel(madridDay(-1), Date.now(), 'Europe/Madrid')}`, { exact: true })).toBeVisible();
	await expect(row.getByText('0 kg since you started · 0 kg in the last 30 days')).toBeVisible();
	await expect(row.getByText('inside the band')).toHaveCount(0);
});

const OFFER = 'Your trend has reached your goal weight. You can switch the chart to a maintenance band.';

/** Goal 80 kg and one weight a fortnight apart (each its own 7-day trend); the last is the day before today. */
async function offered(page: Page) {
	await setGoal(page, 'kg', 'Goal weight (kg)', '80');
	await weigh(page, '82', -31);
	await weigh(page, '80.5', -21);
	await weigh(page, '79.5', -11);
	await weigh(page, '79', -1);
}

test('the offer appears once the trend reaches the goal', async ({ browser, page }) => {
	await freshMember(browser, page);
	await offered(page);
	await hydrated(page, '/weight?range=3m');
	await expect(page.getByText(OFFER, { exact: true })).toBeVisible();
	await expect(page.getByRole('link', { name: 'Set up maintenance' })).toBeVisible();
	await page.getByRole('button', { name: 'Not now' }).click();
	await expect(page.getByText(OFFER)).toBeHidden();
	await expect(page).toHaveURL('/weight?range=3m');
	await expect(page.getByRole('navigation', { name: 'Range' }).getByRole('link', { name: '3 months' })).toHaveAttribute(
		'aria-current',
		'page'
	);
	await page.reload();
	await expect(page.getByRole('heading', { level: 1, name: 'Weight' })).toBeVisible();
	await expect(page.getByText(OFFER)).toHaveCount(0);
	await page.goto('/profile');
	await expect(group(page).getByText('Off', { exact: true })).toBeVisible();
});

test('setting up from the offer', async ({ browser, page }) => {
	await freshMember(browser, page);
	await offered(page);
	await hydrated(page, '/weight');
	await page.getByRole('link', { name: 'Set up maintenance' }).click();
	const sheet = page.getByRole('dialog', { name: 'Turn on maintenance' });
	await expect(sheet.getByLabel('Centre (kg)')).toHaveValue('80');
	await sheet.getByRole('button', { name: 'Turn on' }).click();
	await expect(sheet).toBeHidden();
	await expect(page).toHaveURL('/weight');
	await expect(page.getByRole('list', { name: 'Legend' }).getByText('Band 78 kg to 82 kg')).toBeVisible();
	await expect(page.getByText(OFFER)).toHaveCount(0);
});

test('no offer before the trend reaches the goal', async ({ browser, page }) => {
	await freshMember(browser, page);
	await setGoal(page, 'kg', 'Goal weight (kg)', '80');
	await weigh(page, '82', -2);
	await weigh(page, '81', -1);
	await page.goto('/weight');
	await expect(page.getByRole('heading', { level: 1, name: 'Weight' })).toBeVisible();
	await expect(page.getByText(OFFER)).toHaveCount(0);
});

test('no offer without a goal', async ({ browser, page }) => {
	await freshMember(browser, page);
	await weigh(page, '79', -1);
	await page.goto('/weight');
	await expect(page.getByRole('heading', { level: 1, name: 'Weight' })).toBeVisible();
	await expect(page.getByText(OFFER)).toHaveCount(0);
});

test.describe('without JavaScript', () => {
	test.use({ javaScriptEnabled: false });

	test('turning maintenance on works as plain forms', async ({ browser, page }) => {
		await freshMember(browser, page);
		await setGoal(page, 'kg', 'Goal weight (kg)', '80');
		await page.goto('/profile');
		await group(page).getByRole('link', { name: 'Turn on…' }).click();
		await expect(page).toHaveURL('/profile/maintenance');
		await expect(page.getByRole('heading', { level: 1, name: 'Turn on maintenance' })).toBeVisible();
		await page.getByLabel('Centre (kg)').fill('');
		await page.getByRole('button', { name: 'Turn on' }).click();
		await expect(page.getByText('Enter a centre from 20 to 500 kg').first()).toBeVisible();
		await page.getByLabel('Centre (kg)').fill('80');
		await page.getByRole('button', { name: 'Turn on' }).click();
		await expect(page).toHaveURL('/profile');
		await expect(group(page).getByText(`On since ${madridToday()}. Band 78 kg to 82 kg.`)).toBeVisible();
		await group(page).getByRole('link', { name: 'Turn off' }).click();
		await expect(page).toHaveURL('/profile/maintenance/off');
		await page.getByRole('button', { name: 'Turn off' }).click();
		await expect(page).toHaveURL('/profile');
		await expect(group(page).getByText('Off', { exact: true })).toBeVisible();
	});

	test('Not now works as a plain form', async ({ browser, page }) => {
		await freshMember(browser, page);
		await page.goto('/profile');
		await page.getByLabel('Height (cm)').fill('175');
		await save(page);
		await offered(page);
		await page.goto('/weight');
		await page.getByRole('button', { name: 'Not now' }).click();
		await expect(page).toHaveURL('/weight');
		await expect(page.getByRole('heading', { level: 1, name: 'Weight' })).toBeVisible();
		await expect(page.getByText(OFFER)).toHaveCount(0);
		await page.goto('/profile');
		await expect(page.getByLabel('Height (cm)')).toHaveValue('175');
		await expect(page.getByLabel('Goal weight (kg)')).toHaveValue('80');
		await expect(group(page).getByText('Off', { exact: true })).toBeVisible();
	});
});
