import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { clock } from '@hom3lab/tenant-kit-ui/dates';
import { addMedication, freshMember, hydrated, madridDay } from './glp-setup';

/** The date days from today in Madrid, the zone freshMember's welcome picks, as a date field holds it. */
function madridDate(days: number) {
	const now = new Date(madridDay(days));
	return new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(now);
}

async function axeClean(page: Page) {
	for (const width of [390, 1280]) {
		await page.setViewportSize({ width, height: 844 });
		expect((await new AxeBuilder({ page }).analyze()).violations, `axe at ${width} px`).toEqual([]);
	}
}

/** Saves a one-step schedule for medication on its page: every 7 days at 09:00, or as given, from start (days from
 * today). */
async function weekly(page: Page, medication: string, start: number, { every = '7', at = '09:00' } = {}) {
	await page.goto('/medications');
	const href = await page.getByRole('link', { name: new RegExp(`chedule ${medication}$`) }).getAttribute('href');
	await page.goto(href ?? '');
	await expect(page.getByRole('heading', { level: 1, name: `Schedule for ${medication}` })).toBeVisible();
	await page.getByLabel('Every (days)', { exact: true }).fill(every);
	await page.getByLabel('Starting').fill(madridDate(start));
	await page.getByLabel('At', { exact: true }).fill(at);
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/medications');
}

const nextDose = (page: Page) => page.getByRole('heading', { level: 2, name: 'Next dose' }).locator('xpath=../..');

test('a titrated schedule set from Medications shows the next dose and its countdown on Home', async ({
	browser,
	page
}) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await hydrated(page, '/medications');
	await expect(page.getByText('no schedule')).toBeVisible();
	await page.getByRole('link', { name: 'Set a schedule Ozempic' }).click();
	const sheet = page.getByRole('dialog', { name: 'Schedule for Ozempic' });
	await expect(sheet).toBeVisible();
	await expect(sheet.getByText('glpbuddy follows the plan you enter. It does not suggest doses.')).toBeVisible();
	await expect(sheet.getByLabel('Every (days)', { exact: true })).toHaveValue('7');
	await expect(sheet.getByLabel('Step 1 (mg)')).toHaveValue('0.25');
	await sheet.getByLabel('Starting').fill(madridDate(2));
	await sheet.getByLabel('At', { exact: true }).fill('09:00');
	await sheet.getByRole('button', { name: 'Add a step' }).click();
	await sheet.getByLabel('Step 1, doses').fill('4');
	await sheet.getByLabel('Step 2 (mg)').fill('0.5');
	await expect(sheet.getByText('from then on')).toBeVisible();
	await axeClean(page);
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByText('Schedule saved')).toBeVisible();
	await expect(page.getByText('Ozempic · injection · 0.25 mg every 7 days')).toBeVisible();
	await expect(page.getByText(/^Next dose \d+ \w{3}( \d{4})?$/)).toBeVisible();

	await hydrated(page, '/');
	const block = nextDose(page);
	await expect(block.getByText('Ozempic · 0.25 mg')).toBeVisible();
	await expect(block.getByText(/^Due \w+ 09:00 · in (1 day|\d days)( \d+ hours?)?$/)).toBeVisible();

	await hydrated(page, '/medications');
	await page.getByRole('link', { name: 'Schedule Ozempic' }).click();
	await expect(sheet.getByText('Step 1, dose 1 of 4')).toBeVisible();
	await expect(sheet.getByText('Saving changes future doses only.')).toBeVisible();
});

test('a due day a week or more away, ahead or behind, has its date; Medications says a late dose as Home does', async ({
	browser,
	page
}) => {
	const spoken = (days: number, date: boolean) =>
		new Intl.DateTimeFormat('en-GB', {
			timeZone: 'Europe/Madrid',
			weekday: 'long',
			...(date ? { day: 'numeric', month: 'long' } : {})
		}).format(madridDay(days));
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	const due = async (start: number, when: { every?: string; at?: string }) => {
		await weekly(page, 'Ozempic', start, when);
		const onMedications = await page.getByText(/^(Next dose|Due since) /).innerText();
		await page.goto('/');
		return { home: await nextDose(page).getByText(/^Due /).innerText(), medications: onMedications };
	};
	/** How many times 24 hours that time in Madrid is away: a clock change makes it one more or less at some hours. */
	const daysTo = (days: number, at: string) => {
		const instants = ['+01:00', '+02:00'].map((offset) => Date.parse(`${madridDate(days)}T${at}${offset}`));
		return Math.floor(((instants.find((ms) => clock(ms, 'Europe/Madrid') === at) ?? NaN) - Date.now()) / 86_400_000);
	};
	// Midnight a week from today is less than seven times 24 hours away, and has today's weekday.
	const week = await due(7, { at: '00:00' });
	expect(week.home).toMatch(new RegExp(`^Due ${spoken(7, true)} 00:00 · in ${daysTo(7, '00:00')} days`));
	expect(week.medications).toMatch(/^Next dose /);
	const near = await due(6, { at: '23:59' });
	expect(near.home).toMatch(new RegExp(`^Due ${spoken(6, false)} 23:59 · in ${daysTo(6, '23:59')} days`));
	const late = await due(-6, { every: '14', at: '00:00' });
	expect(late.home).toBe(`Due since ${spoken(-6, false)} 00:00`);
	expect(late.medications).toBe(late.home);
	const later = await due(-8, { every: '14' });
	expect(later.home).toBe(`Due since ${spoken(-8, true)} 09:00`);
	expect(later.medications).toBe(later.home);
});

test('the step chosen is the one its row names: an empty row before it does not move it, its own empty row is refused', async ({
	browser,
	page
}) => {
	const stored = async () => {
		const res = await page.request.get('/export/data?format=json');
		const { schedules, schedule_steps: steps } = (await res.json()).tables;
		return {
			amounts: steps.map((s: { amount_minor: number }) => s.amount_minor),
			position: schedules.map((s: { position_step: number }) => s.position_step)
		};
	};
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await hydrated(page, '/medications');
	await page.getByRole('link', { name: 'Set a schedule Ozempic' }).click();
	const sheet = page.getByRole('dialog', { name: 'Schedule for Ozempic' });
	await sheet.getByRole('button', { name: 'Add a step' }).click();
	await sheet.getByRole('button', { name: 'Add a step' }).click();
	await sheet.getByLabel('Step 3 (mg)').fill('1');
	await sheet.getByLabel('Step 1 (mg)').fill('');
	await sheet.getByLabel('Step', { exact: true }).selectOption('2');
	await sheet.getByRole('button', { name: 'Save', exact: true }).click();
	const own = sheet.getByLabel('Step 2 (mg)');
	await expect(own).toHaveAccessibleDescription(/Enter an amount, like 0\.25$/);
	expect(await stored()).toEqual({ amounts: [], position: [] });

	await own.fill('0.5');
	await sheet.getByLabel('Step 2, doses').fill('4');
	await sheet.getByRole('button', { name: 'Save', exact: true }).click();
	await expect(sheet).toBeHidden();
	expect(await stored()).toEqual({ amounts: [500, 1000], position: [1] });
	await expect(page.getByText('Ozempic · injection · 0.5 mg every 7 days')).toBeVisible();
});

test('a late dose asks the question; "Decide later" leaves it on Home, "Count from this dose" moves the next dose', async ({
	browser,
	page
}) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await weekly(page, 'Ozempic', -2);
	await hydrated(page, '/');
	await expect(nextDose(page).getByText(/^Due since \w+ 09:00$/)).toBeVisible();
	await nextDose(page).getByRole('link', { name: 'Log dose' }).click();
	const sheet = page.getByRole('dialog', { name: 'Log dose' });
	await expect(sheet.getByText(/^Your dose due \w+ \d+ \w+$/)).toBeVisible();
	await expect(sheet.getByLabel('Amount')).toHaveValue('0.25');
	await sheet.getByRole('button', { name: 'Save' }).click();
	const question = page.getByRole('dialog', { name: 'A question about a dose' });
	await expect(question.getByText(/^This Ozempic dose is [23] days later than planned\. What about your next doses\?$/)).toBeVisible();
	await axeClean(page);
	await question.getByRole('link', { name: 'Decide later' }).click();
	await expect(question).toBeHidden();
	const row = page.getByText(/^Your Ozempic dose on \d+ \w{3}( \d{4})? was [23] days later than planned\./);
	await expect(row).toContainText('planned. Keep your usual day, or count from that dose?');
	await page.getByRole('link', { name: 'Answer' }).click();
	await question.getByRole('button', { name: 'Continue' }).click();
	await expect(question.getByText('Choose one').first()).toBeVisible();
	await question.getByRole('radio', { name: /^Count from this dose/ }).check();
	await question.getByRole('button', { name: 'Continue' }).click();
	await expect(question).toBeHidden();
	await expect(row).toBeHidden();
	await expect(nextDose(page).getByText(/^Due \w+ \d+ \w+ 09:00 · in [67] days/)).toBeVisible();
});

test('two late doses each ask about their own medication, a long name of one’s own at 200 % text on a phone too', async ({
	browser,
	page
}) => {
	test.setTimeout(120_000);
	const own = 'Compounded semaglutidecyanocobalamin, pharmacy vial 5 mg/ml';
	await freshMember(browser, page);
	await addMedication(page, 'Zepbound (tirzepatide, injection)', '2.5 mg');
	await page.goto('/medications/new');
	await page.getByRole('radio', { name: 'Something else' }).check();
	await page.getByLabel('Name', { exact: true }).fill(own);
	await page.getByRole('radio', { name: 'units' }).check();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/medications');
	for (const [name, amount] of [['Zepbound', '2.5'], [own, '20']]) {
		const link = page.getByRole('link', { name: `chedule ${name}` });
		await page.goto((await link.getAttribute('href')) ?? '');
		await page.getByLabel('Starting').fill(madridDate(-2));
		await page.getByLabel('Step 1 (').fill(amount);
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page).toHaveURL('/medications');
	}
	for (const [name, amount] of [['Zepbound', '2.5'], [own, '20']]) {
		await hydrated(page, '/doses/new');
		await page.getByRole('radio', { name }).check();
		await page.getByLabel('Amount').fill(amount);
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page).toHaveURL(/^[^?]*\/doses\/[\w-]+\/question$/);
		await expect(page.getByText(`This ${name} dose is `)).toBeVisible();
	}

	await page.setViewportSize({ width: 360, height: 800 });
	const question = page.getByRole('dialog', { name: 'A question about a dose' });
	for (const name of ['Zepbound', own]) {
		await hydrated(page, '/');
		await page.evaluate(() => (document.documentElement.style.fontSize = '200%'));
		const row = page.getByText(new RegExp(`^Your ${name} dose on \\d+ \\w{3}( \\d{4})? was [23] days later than planned\\.`));
		await expect(row).toBeVisible();
		await page.getByRole('link', { name: `Answer ${name}`, exact: true }).click();
		const asks = question.getByText(new RegExp(`^This ${name} dose is [23] days later than planned\\. What about your next doses\\?$`));
		await expect(asks).toBeVisible();
		for (const words of [row, asks]) {
			expect(await words.evaluate((el) => el.scrollWidth <= el.clientWidth), `${name} fits`).toBe(true);
		}
		expect(await question.evaluate((el) => el.scrollWidth <= el.clientWidth), 'the sheet does not scroll sideways').toBe(true);
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
	}
});

test('a dose is skipped from Home behind its confirm and stays on the timeline as skipped', async ({
	browser,
	page
}) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await weekly(page, 'Ozempic', 1);
	await hydrated(page, '/');
	await expect(nextDose(page).getByText(/^Due \w+ 09:00 · in /)).toBeVisible();
	await nextDose(page).getByRole('link', { name: 'Skip this dose' }).click();
	const sheet = page.getByRole('dialog', { name: 'Skip this dose' });
	await expect(
		sheet.getByText(/^Skip the dose due \w+ \d+ \w+\? It stays in your timeline as skipped and your plan does not move on\.$/)
	).toBeVisible();
	await expect(sheet.getByText('You cannot take this back.', { exact: true })).toBeVisible();
	await axeClean(page);
	await sheet.getByRole('button', { name: 'Skip this dose' }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByText('Dose skipped')).toBeVisible();
	await expect(nextDose(page).getByText(/^Due \w+ \d+ \w+ 09:00 · in (7|8) days/)).toBeVisible();
	await page.goto('/timeline');
	await expect(page.getByText('Skipped · Ozempic 0.25 mg')).toBeVisible();
});

test('a dose settled on another device leaves only the sentence and Close, and Home catches up', async ({
	browser,
	context,
	page
}) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await weekly(page, 'Ozempic', 1);
	const other = await context.newPage();
	const skip = page.getByRole('dialog', { name: 'Skip this dose' });

	await hydrated(page, '/');
	await nextDose(page).getByRole('link', { name: 'Skip this dose' }).click();
	await expect(skip).toBeVisible();
	await hydrated(other, '/');
	await nextDose(other).getByRole('link', { name: 'Skip this dose' }).click();
	await other.getByRole('dialog').getByRole('button', { name: 'Skip this dose' }).click();
	await expect(other.getByText('Dose skipped')).toBeVisible();
	await skip.getByRole('button', { name: 'Skip this dose' }).click();
	await expect(skip.getByRole('alert')).toHaveText(/This dose is no longer due, so it can.t be skipped\./);
	await expect(skip.getByRole('button', { name: 'Skip this dose' })).toHaveCount(0);
	await expect(skip.getByText('Skip the dose due')).toHaveCount(0);
	await expect(nextDose(page).getByText(/^Due \w+ \d+ \w+ 09:00 · in (7|8) days/)).toHaveCount(0);
	await skip.getByRole('button', { name: 'Close' }).last().click();
	await expect(skip).toBeHidden();
	await expect(nextDose(page).getByText(/^Due \w+ \d+ \w+ 09:00 · in (7|8) days/)).toBeVisible();

	// The late question, answered elsewhere while it is open here.
	await addMedication(page, 'Mounjaro (tirzepatide, injection)', '2.5 mg');
	await weekly(page, 'Mounjaro', -2);
	await hydrated(page, '/doses/new');
	await page.getByRole('radio', { name: 'Mounjaro' }).check();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL(/\/question$/);
	const question = page.getByRole('dialog', { name: 'A question about a dose' });
	await hydrated(page, '/');
	await page.getByRole('link', { name: 'Answer' }).click();
	await question.getByRole('radio', { name: /^Count from this dose/ }).check();
	await hydrated(other, '/');
	await other.getByRole('link', { name: 'Answer' }).click();
	await other.getByRole('radio', { name: /^Keep my usual day/ }).check();
	await other.getByRole('button', { name: 'Continue' }).click();
	await expect(other.getByText('Answer saved')).toBeVisible();
	await question.getByRole('button', { name: 'Continue' }).click();
	await expect(question.getByRole('alert')).toHaveText('This question is no longer open.');
	await expect(question.getByRole('radio')).toHaveCount(0);
	await expect(question.getByRole('button', { name: 'Continue' })).toHaveCount(0);
	await page.keyboard.press('Escape');
	await expect(question).toBeHidden();
	await expect(page.getByRole('link', { name: 'Answer' })).toHaveCount(0);
});

test('a question, a schedule or a skip that is gone keeps the page, which says what happened and is read again', async ({
	browser,
	context,
	page
}) => {
	test.setTimeout(120_000);
	await freshMember(browser, page);
	const other = await context.newPage();
	// The newest toast; the one before it may still be leaving.
	const says = (sentence: string) =>
		expect(page.locator('[data-sonner-toast]').first()).toHaveText(new RegExp(`^\\s*${sentence}\\.\\s*$`));
	const answer = page.getByRole('link', { name: 'Answer' });
	/** A late dose of medication asks its question, which stays on Home; its address. */
	const asked = async (medication: string) => {
		await weekly(page, medication, -2);
		await hydrated(page, '/doses/new');
		if (medication !== 'Ozempic') await page.getByRole('radio', { name: medication }).check();
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page).toHaveURL(/\/question$/);
		await hydrated(page, '/');
		return (await answer.getAttribute('href')) ?? '';
	};

	// The question was answered: its dose is still there.
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	const answered = await asked('Ozempic');
	await hydrated(other, answered);
	await other.getByRole('radio', { name: /^Count from this dose/ }).check();
	await other.getByRole('button', { name: 'Continue' }).click();
	await expect(other).toHaveURL('/');
	await answer.click();
	await says('This question is no longer open');
	await expect(page).toHaveURL('/');
	await expect(answer).toHaveCount(0);

	// The scheduled dose was skipped.
	const due = nextDose(page).getByText(/^Due /);
	const before = await due.innerText();
	const skip = nextDose(page).getByRole('link', { name: 'Skip this dose Ozempic' });
	const skipped = (await skip.getAttribute('href')) ?? '';
	await hydrated(other, skipped);
	await other.getByRole('button', { name: 'Skip this dose' }).click();
	await expect(other).toHaveURL('/');
	await skip.click();
	await says('This dose is no longer due');
	await expect(page).toHaveURL('/');
	await expect(due).not.toHaveText(before);

	// The question's dose was deleted, and then its medication, which had no other.
	await addMedication(page, 'Mounjaro (tirzepatide, injection)', '2.5 mg');
	const deleted = await asked('Mounjaro');
	await hydrated(other, deleted.replace('/question', ''));
	await other.getByText('Delete this dose', { exact: true }).click();
	await other.getByRole('button', { name: 'Yes, delete this dose' }).click();
	await expect(other).toHaveURL('/timeline');
	await answer.click();
	await says('This entry was deleted on another device');
	await expect(page).toHaveURL('/');
	await expect(answer).toHaveCount(0);
	await hydrated(page, '/medications');
	const schedule = (name: string) => page.getByRole('link', { name: `Schedule ${name}` });
	await hydrated(other, '/medications');
	await other.getByRole('link', { name: 'Delete Mounjaro' }).click();
	await other.getByRole('button', { name: 'Yes, delete this medication' }).click();
	await expect(other.getByText('Medication deleted')).toBeVisible();
	await schedule('Mounjaro').click();
	await says('This entry was deleted on another device');
	await expect(page).toHaveURL('/medications');
	await expect(schedule('Mounjaro')).toHaveCount(0);

	// An archived medication was not deleted either, on opening its schedule and on saving it.
	const sheet = page.getByRole('dialog', { name: 'Schedule for Ozempic' });
	const restore = (at: Page) => at.getByRole('button', { name: 'Restore Ozempic' });
	const archive = async () => {
		await hydrated(other, '/medications');
		await other.getByRole('link', { name: 'Archive Ozempic' }).click();
		await other.getByRole('dialog').getByRole('button', { name: 'Archive' }).click();
		await expect(restore(other)).toBeVisible();
	};
	await archive();
	await schedule('Ozempic').click();
	await says('This medication was archived on another device');
	await expect(page).toHaveURL('/medications');
	await restore(page).click();
	await schedule('Ozempic').click();
	await expect(sheet).toBeVisible();
	await archive();
	await sheet.getByRole('button', { name: 'Save', exact: true }).click();
	await expect(sheet.getByText('This medication was archived on another device.')).toBeVisible();
	await sheet.getByRole('button', { name: 'Cancel' }).click();
	await expect(restore(page)).toBeVisible();

	for (const path of [answered, skipped, deleted]) expect((await page.goto(path))?.status(), path).toBe(404);
});

test('a skip refused after its sheet was closed is said, and Home catches up', async ({ browser, context, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await weekly(page, 'Ozempic', 1);
	const other = await context.newPage();
	await hydrated(page, '/');
	const skip = page.getByRole('dialog', { name: 'Skip this dose' });
	await nextDose(page).getByRole('link', { name: 'Skip this dose' }).click();
	await expect(skip).toBeVisible();
	await hydrated(other, '/');
	await nextDose(other).getByRole('link', { name: 'Skip this dose' }).click();
	await other.getByRole('dialog').getByRole('button', { name: 'Skip this dose' }).click();
	await expect(other.getByText('Dose skipped')).toBeVisible();
	let release = () => {};
	const closed = new Promise<void>((resolve) => (release = resolve));
	await page.route(/\/skip$/, async (route) => {
		if (route.request().method() !== 'POST') return route.fallback();
		const response = await route.fetch();
		await closed;
		await route.fulfill({ response });
	});
	await skip.getByRole('button', { name: 'Skip this dose' }).click();
	await page.keyboard.press('Escape');
	await expect(skip).toBeHidden();
	await expect(nextDose(page).getByText(/^Due \w+ \d+ \w+ 09:00 · in (7|8) days/)).toHaveCount(0);
	release();
	await expect(page.getByText(/Couldn.t save\. This dose is no longer due, so it can.t be skipped\./)).toBeVisible();
	await expect(nextDose(page).getByText(/^Due \w+ \d+ \w+ 09:00 · in (7|8) days/)).toBeVisible();
});

test('Restore says that the schedule stays paused, and leads to it', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await weekly(page, 'Ozempic', 1);
	await hydrated(page, '/doses/new');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL(/\/timeline|\/question/);
	await hydrated(page, '/medications');
	await page.getByRole('link', { name: 'Archive Ozempic' }).click();
	await page.getByRole('dialog', { name: 'Archive medication' }).getByRole('button', { name: 'Archive' }).click();
	await page.getByRole('button', { name: 'Restore Ozempic' }).click();
	const toast = page.locator('[data-sonner-toast]').last();
	await expect(toast).toContainText('Medication restored. Its schedule is paused.');
	await expect(page.getByText('Paused', { exact: true })).toBeVisible();
	await toast.getByRole('button', { name: 'Schedule' }).click();
	const sheet = page.getByRole('dialog', { name: 'Schedule for Ozempic' });
	await expect(sheet.getByRole('button', { name: 'Resume this schedule' })).toBeVisible();
	await sheet.getByRole('button', { name: 'Cancel' }).click();
	await expect(sheet).toBeHidden();
	await expect(page).toHaveURL('/medications');
});

test('a schedule is paused and resumed', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await weekly(page, 'Ozempic', 1);
	await hydrated(page, '/medications');
	await page.getByRole('link', { name: 'Schedule Ozempic' }).click();
	const sheet = page.getByRole('dialog', { name: 'Schedule for Ozempic' });
	await sheet.getByRole('button', { name: 'Pause this schedule' }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByText('Schedule paused')).toBeVisible();
	await page.goto('/');
	await expect(nextDose(page).getByText('Paused', { exact: true })).toBeVisible();
	await hydrated(page, '/medications');
	await page.getByRole('link', { name: 'Schedule Ozempic' }).click();
	await sheet.getByRole('button', { name: 'Resume this schedule' }).click();
	await expect(sheet).toBeHidden();
	await page.goto('/');
	await expect(nextDose(page).getByText(/^Due \w+ 09:00 · in /)).toBeVisible();
});

test.describe('without JavaScript', () => {
	test.use({ javaScriptEnabled: false });

	test('the schedule form is a page: a step is added and the schedule saved', async ({ browser, page }) => {
		await freshMember(browser, page);
		await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
		await page.goto('/medications');
		await page.getByRole('link', { name: 'Set a schedule Ozempic' }).click();
		await expect(page.getByRole('heading', { level: 1, name: 'Schedule for Ozempic' })).toBeVisible();
		await page.getByLabel('Step 1 (mg)').fill('0.25');
		await page.getByRole('button', { name: 'Add a step' }).click();
		await expect(page.getByLabel('Step 2 (mg)')).toBeVisible();
		await page.getByLabel('Step 1, doses').fill('4');
		await page.getByLabel('Step 2 (mg)').fill('0.5');
		await page.getByLabel('Every (days)', { exact: true }).fill('0');
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page.getByText('Enter a whole number of days from 1 to 60').first()).toBeVisible();
		await expect(page.getByLabel('Step 2 (mg)')).toHaveValue('0.5');
		await page.getByLabel('Every (days)', { exact: true }).fill('7');
		await page.getByRole('button', { name: 'Save' }).click();
		await expect(page).toHaveURL('/medications');
		await expect(page.getByText('Ozempic · injection · 0.25 mg every 7 days')).toBeVisible();
	});
});
