import { expect, test, type Page } from '@playwright/test';
import { addMedication, freshMember } from './glp-setup';

/** The date days from today in Madrid, the zone freshMember's welcome picks, as a date field holds it. */
function madridDate(days: number) {
	return new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(Date.now() + days * 86_400_000);
}

/** Logs a dose of the only (or the named) medication on its own page, days from today at 09:00. */
async function doseOn(page: Page, amount: string, days: number, medication?: string) {
	await page.goto('/doses/new');
	if (medication) await page.getByRole('radio', { name: medication }).check();
	await page.getByLabel('Amount').fill(amount);
	await page.getByLabel('Date').fill(madridDate(days));
	await page.getByLabel('Time').fill('09:00');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/timeline');
}

const DISCLAIMER =
	'Estimated from the doses you logged and published averages for this medication. It is not a measurement of your body and not medical advice.';

test('the level page draws a curve, its numbers and how it is worked out', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/level');
	await expect(page.getByRole('heading', { level: 1, name: 'Estimated level' })).toBeVisible();
	await expect(page.getByText('No doses yet, so there is nothing to estimate.')).toBeVisible();
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -7);
	await doseOn(page, '0.5', 0);
	await page.goto('/level');
	await expect(page.getByText(DISCLAIMER)).toBeVisible();
	await expect(page.getByRole('img', { name: /^Estimated level from \d+ \w+ \d{4} to \d+ \w+ \d{4}/ })).toBeVisible();
	await expect(page.getByText(/^Ozempic: about [\d.]+ mg$/)).toBeVisible();
	await expect(page.getByRole('heading', { name: 'Peaks and troughs in this range' })).toBeVisible();
	await expect(page.getByText(/^Peak [\d.]+ mg on /)).toBeVisible();
	await expect(page.getByText(/^Lowest [\d.]+ mg on /)).toBeVisible();
	await page.getByText('Chart data').click();
	const table = page.getByRole('region', { name: 'Chart data' });
	await expect(table.getByRole('columnheader', { name: 'Now' })).toBeVisible();
	await expect(table.getByRole('row')).toHaveCount(2);
	await page.getByText('How this is worked out').click();
	await expect(
		page.getByText(
			'Each dose is assumed to be absorbed and then cleared at steady rates, using two published averages for Ozempic: a half-life of 168 hours and a time to peak of 48 hours.'
		)
	).toBeVisible();
	await expect(page.getByText(/^Source: OZEMPIC .*, 12\.3, revised 5\/2026\. Catalogue version 1\.$/)).toBeVisible();
	await expect(
		page.getByText('It does not know your weight, your kidneys, where you injected or what you ate.')
	).toBeVisible();
});

test('two medications draw as a percentage of each one’s peak', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -3);
	await page.goto('/medications/new');
	await page.getByRole('radio', { name: 'Something else' }).check();
	await page.getByLabel('Name', { exact: true }).fill('My pen');
	await page.getByRole('radio', { name: 'Injection', exact: true }).check();
	await page.getByRole('radio', { name: 'units' }).check();
	await page.getByLabel('Half-life, in hours').fill('24');
	await page.getByLabel('Time to peak, in hours').fill('6');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/medications');
	await doseOn(page, '20', -1, 'My pen');
	await page.goto('/level');
	await expect(page.getByText("% of each medication's peak in this range")).toBeVisible();
	const legend = page.getByRole('list', { name: 'Legend' });
	await expect(legend.getByText('Ozempic')).toBeVisible();
	await expect(legend.getByText('My pen')).toBeVisible();
	await expect(page.getByText(/^Ozempic: about [\d.]+ mg$/)).toBeVisible();
	await expect(page.getByText(/^My pen: about [\d.]+ units$/)).toBeVisible();
});

test('a custom medication without values says what is missing', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/medications/new');
	await page.getByRole('radio', { name: 'Something else' }).check();
	await page.getByLabel('Name', { exact: true }).fill('Unknown pen');
	await page.getByRole('radio', { name: 'Injection', exact: true }).check();
	await page.getByRole('radio', { name: 'mg' }).check();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/medications');
	await doseOn(page, '1', -1);
	await page.goto('/level');
	const missing = page.getByRole('link', { name: 'Add a half-life and a time to peak to see an estimate' });
	await expect(missing).toBeVisible();
	await missing.click();
	await page.getByLabel('Half-life, in hours').fill('24');
	await page.getByLabel('Time to peak, in hours').fill('6');
	await page.getByRole('button', { name: 'Save' }).click();
	await page.goto('/level');
	await expect(page.getByText(/^Unknown pen: about [\d.]+ mg$/)).toBeVisible();
	await expect(
		page.getByText('Estimated from the doses you logged and the half-life and time to peak you entered.')
	).toBeVisible();
	await page.getByText('How this is worked out').click();
	await expect(page.getByText('Your own values.')).toBeVisible();
});

test('a schedule adds the planned part', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -1);
	await page.goto('/medications');
	await page.getByRole('link', { name: 'Set a schedule Ozempic' }).click();
	await page.getByLabel('Starting').fill(madridDate(-1));
	await page.getByLabel('At', { exact: true }).fill('09:00');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/medications');
	await page.goto('/level');
	await expect(page.getByRole('heading', { name: 'Planned' })).toBeVisible();
	await expect(page.locator('#level-summary').getByText(/about [\d.]+ mg if you take 0\.25 mg on time$/)).toBeVisible();
});

test('the ranges keep the page', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -1);
	await page.goto('/level');
	for (const name of ['2 weeks', '1 month', '3 months', '6 months', 'All']) {
		await page.getByRole('navigation', { name: 'Range' }).getByRole('link', { name }).click();
		await expect(page.getByRole('navigation', { name: 'Range' }).getByRole('link', { name })).toHaveAttribute(
			'aria-current',
			'page'
		);
		await expect(page.getByText(/^Ozempic: about [\d.]+ mg$/)).toBeVisible();
	}
});

test('Home shows the estimated level now', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await doseOn(page, '0.25', -1);
	await page.goto('/');
	const card = page.getByRole('heading', { level: 2, name: 'Estimated level now' }).locator('xpath=../..');
	await expect(card.getByText(/^Ozempic: about [\d.]+ mg$/)).toBeVisible();
	await expect(card.getByText(DISCLAIMER)).toBeVisible();
	await expect(card.getByRole('link', { name: 'Estimated level' })).toBeVisible();
});

test('two medications of one name draw without a key clash, and the axis never goes below zero', async ({
	browser,
	page
}) => {
	await freshMember(browser, page);
	const errors: string[] = [];
	page.on('pageerror', (err) => errors.push(err.message));
	const addPen = async () => {
		await page.goto('/medications/new');
		await page.getByRole('radio', { name: 'Something else' }).check();
		await page.getByLabel('Name', { exact: true }).fill('My pen');
		await page.getByRole('radio', { name: 'Injection', exact: true }).check();
		await page.getByRole('radio', { name: 'mg' }).check();
		await page.getByLabel('Half-life, in hours').fill('24');
		await page.getByLabel('Time to peak, in hours').fill('6');
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page).toHaveURL('/medications');
	};
	await addPen();
	await doseOn(page, '0.25', -2);
	await page.goto('/medications');
	await page.getByRole('link', { name: 'Edit My pen' }).click();
	await page.getByText('Archive this medication').click();
	await page.getByRole('button', { name: 'Archive' }).click();
	await expect(page.getByText('Medication archived')).toBeVisible();
	await addPen();
	await doseOn(page, '0.5', -1);
	for (const path of ['/level', '/']) {
		await page.goto(path);
		await page.waitForLoadState('networkidle');
		await expect(page.getByText(/^My pen: about [\d.]+ mg$/)).toBeVisible();
		await expect(page.getByText(/^My pen \(archived\): about [\d.]+ mg$/)).toBeVisible();
		const ticks = await page.locator('[data-tick]').allTextContents();
		expect(ticks.length).toBeGreaterThan(0);
		expect(ticks.filter((t) => t.trimStart().startsWith('-') || t.trimStart().startsWith('−'))).toEqual([]);
	}
	expect(errors).toEqual([]);
});
