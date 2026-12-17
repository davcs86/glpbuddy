import { expect, test, type Page } from '@playwright/test';
import { freshMember, hydrated } from './glp-setup';

/** Today's date as Profile writes it in Madrid, the zone freshMember's welcome picks. */
const madridToday = () =>
	new Intl.DateTimeFormat('en-GB', { timeZone: 'Europe/Madrid', day: 'numeric', month: 'short', year: 'numeric' }).format(
		Date.now()
	);

/** Saves the profile form and waits for its answer. */
async function save(page: Page) {
	await page.getByRole('button', { name: 'Save', exact: true }).click();
	await expect(page.getByText('Saved', { exact: true })).toBeVisible();
}

/** Sets the weight unit and a goal on Profile, as typed in that unit. */
async function setGoal(page: Page, unit: 'kg' | 'lb' | 'st and lb', label: string, goal: string) {
	await page.goto('/profile');
	await page.getByRole('radio', { name: unit, exact: true }).check();
	await save(page);
	await page.getByLabel(label).fill(goal);
	await save(page);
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
	const text = `On since ${madridToday()}. Band 145 lb to 155 lb.`;
	await expect(group(page).getByText(text)).toBeVisible();

	await page.goto('/profile');
	await page.getByLabel('Time zone').selectOption('America/Mexico_City');
	await save(page);
	await expect(group(page).getByText(text)).toBeVisible();

	await page.getByRole('radio', { name: 'kg', exact: true }).check();
	await save(page);
	await page.getByRole('radio', { name: 'lb', exact: true }).check();
	await save(page);
	await expect(group(page).getByText(text)).toBeVisible();
	// The band is still typed in pounds: the sheet's kept values say so.
	await hydrated(page, '/profile');
	await group(page).getByRole('link', { name: 'Edit' }).click();
	const edit = page.getByRole('dialog', { name: 'Edit maintenance' });
	await expect(edit.locator('input[name="centre_kept_unit"]')).toHaveValue('lb');
	await expect(edit.locator('input[name="half_kept_unit"]')).toHaveValue('lb');
	await expect(edit.locator('input[name="centre_kept_value"]')).toHaveValue('15000');
	await expect(edit.locator('input[name="half_kept_value"]')).toHaveValue('500');
	await page.goto('/profile');
	await expect(group(page).getByText(text)).toBeVisible();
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
});
