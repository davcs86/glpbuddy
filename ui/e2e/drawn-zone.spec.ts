import { expect, test, type Page } from '@playwright/test';
import { addMedication, freshMember, hydrated, madridDay, signInMember } from './glp-setup';

// A date and a time mean what they did in the zone their form was drawn in, whatever the profile says when it is saved:
// "Past entries do not move." The stored instants are read from the export.

const COLUMN = { doses: 'taken_at', weights: 'measured_at', side_effects: 'occurred_at', intakes: 'at' };
type Table = keyof typeof COLUMN;

async function instants(page: Page, table: Table): Promise<string[]> {
	const res = await page.request.get('/export/data?format=json');
	expect(res.status()).toBe(200);
	const rows: Record<string, string>[] = (await res.json()).tables[table];
	return rows.map((r) => r[COLUMN[table]]).sort();
}

/** Changes the person's time zone on another device. */
async function zoneElsewhere(page: Page, zone: string) {
	const other = await page.context().newPage();
	await other.goto('/profile');
	await other.getByLabel('Time zone').selectOption(zone);
	await Promise.all([
		other.waitForResponse((r) => r.request().method() === 'POST'),
		other.getByRole('button', { name: 'Save', exact: true }).click()
	]);
	await other.goto('/profile');
	await expect(other.getByLabel('Time zone')).toHaveValue(zone);
	await other.close();
}

const save = (page: Page) =>
	Promise.all([
		page.waitForResponse((r) => r.request().method() === 'POST'),
		page.getByRole('button', { name: 'Save', exact: true }).click()
	]);

async function when(page: Page, date: string, time: string) {
	await page.getByLabel('Date', { exact: true }).fill(date);
	await page.getByLabel('Time', { exact: true }).fill(time);
}

/** The date and time of an instant on a clock in zone. */
const wall = (ms: number, zone: string) =>
	new Intl.DateTimeFormat('sv-SE', { timeZone: zone, dateStyle: 'short', timeStyle: 'short' }).format(ms).split(' ');

test('a new entry of every kind is stored at the time typed in the zone its form was drawn in', async ({
	browser,
	page
}) => {
	test.setTimeout(90_000);
	await freshMember(browser, page);
	await addMedication(page, 'Mounjaro (tirzepatide, injection)', '5 mg');
	const add = async (path: string, date: string, time: string, fill?: () => Promise<void>) => {
		await zoneElsewhere(page, 'Europe/Madrid');
		await hydrated(page, path);
		await when(page, date, time);
		await fill?.();
		await zoneElsewhere(page, 'America/New_York');
		await save(page);
		await expect(page).not.toHaveURL(new RegExp('/new'));
	};
	await add('/doses/new', '2026-12-20', '09:00');
	expect(await instants(page, 'doses')).toEqual(['2026-12-20T08:00:00Z']);
	// 02:30 is skipped that night in Madrid, and only there: it lands just after the change.
	await add('/weight/new', '2026-03-29', '02:30', () => page.getByLabel('Weight (kg)').fill('80'));
	expect(await instants(page, 'weights')).toEqual(['2026-03-29T01:30:00Z']);
	// 02:30 comes twice that night in Madrid.
	await add('/side-effects/new', '2026-10-25', '02:30', () => page.getByRole('checkbox', { name: 'Nausea' }).check());
	expect(await instants(page, 'side_effects')).toEqual(['2026-10-25T01:30:00Z']);
	await add('/intake/new?kind=protein', '2026-07-01', '00:10', () => page.getByLabel('Amount (g)').fill('30'));
	expect(await instants(page, 'intakes')).toEqual(['2026-06-30T22:10:00Z']);

	// What is shown afterwards follows the profile.
	await page.goto('/timeline?range=custom&from=2026-12-20&to=2026-12-20');
	await expect(page.getByRole('link', { name: /03:00.*Dose · Mounjaro/ })).toBeVisible();
});

test('an entry edited after the zone changed elsewhere stays where it was', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Mounjaro (tirzepatide, injection)', '5 mg');
	await hydrated(page, '/doses/new');
	await when(page, '2026-12-20', '09:00');
	await save(page);
	await expect(page).toHaveURL('/timeline');
	expect(await instants(page, 'doses')).toEqual(['2026-12-20T08:00:00Z']);
	await page.goto('/timeline?range=custom&from=2026-12-20&to=2026-12-20');
	const dose = (await page.getByRole('link', { name: /Dose · Mounjaro/ }).getAttribute('href')) ?? '';

	await hydrated(page, dose);
	await zoneElsewhere(page, 'Asia/Tokyo');
	await page.getByLabel('Note').fill('only the note');
	await save(page);
	await expect(page).toHaveURL('/timeline');
	expect(await instants(page, 'doses')).toEqual(['2026-12-20T08:00:00Z']);

	// A time that is changed is read in the zone the form was drawn in: 17:00 there became 18:30.
	await hydrated(page, dose);
	await expect(page.getByLabel('Time', { exact: true })).toHaveValue('17:00');
	await zoneElsewhere(page, 'Europe/Madrid');
	await page.getByLabel('Time', { exact: true }).fill('18:30');
	await save(page);
	await expect(page).toHaveURL('/timeline');
	expect(await instants(page, 'doses')).toEqual(['2026-12-20T09:30:00Z']);
});

test('an edit that leaves the date and time alone keeps the instant, its seconds and its side of the clock change', async ({
	browser,
	page
}) => {
	await freshMember(browser, page);
	// A tap is stored to the second.
	await hydrated(page, '/intake');
	await expect(async () => {
		if ((await instants(page, 'intakes')).some((at) => !at.endsWith(':00Z'))) return;
		await page.getByRole('button', { name: '+250 ml' }).click();
		expect((await instants(page, 'intakes')).some((at) => !at.endsWith(':00Z'))).toBe(true);
	}).toPass({ timeout: 10_000 });
	const before = await instants(page, 'intakes');
	await page.goto('/intake');
	const links = await page.getByRole('link', { name: /Water 250 ml/ }).evaluateAll((a) => a.map((x) => x.getAttribute('href') ?? ''));
	for (const href of links) {
		await hydrated(page, href);
		await page.getByLabel('Note').fill('only the note');
		await save(page);
		await expect(page).toHaveURL('/intake');
	}
	expect(await instants(page, 'intakes')).toEqual(before);

	// 02:30 comes twice in Madrid that night; this is the first.
	await zoneElsewhere(page, 'Atlantic/Reykjavik');
	await hydrated(page, '/weight/new');
	await when(page, '2026-10-25', '00:30');
	await page.getByLabel('Weight (kg)').fill('80');
	await save(page);
	await expect(page).toHaveURL('/weight');
	await zoneElsewhere(page, 'Europe/Madrid');
	await page.goto('/weight?range=start');
	const weight = (await page.getByRole('link', { name: /80 kg$/ }).getAttribute('href')) ?? '';
	await hydrated(page, weight);
	await expect(page.getByLabel('Time')).toHaveValue('02:30');
	await page.getByLabel('Weight (kg)').fill('81');
	await save(page);
	await expect(page).toHaveURL('/weight');
	expect(await instants(page, 'weights')).toEqual(['2026-10-25T00:30:00Z']);
});

test('"in the future" is asked of the time in the zone the form was drawn in', async ({ browser, page }) => {
	await freshMember(browser, page);
	await zoneElsewhere(page, 'Asia/Tokyo');
	await hydrated(page, '/weight/new');
	await page.getByLabel('Weight (kg)').fill('80');
	await zoneElsewhere(page, 'America/New_York');
	const now = Date.now();
	await save(page);
	await expect(page).toHaveURL('/weight');
	const [at] = await instants(page, 'weights');
	expect(Math.abs(Date.parse(at) - now)).toBeLessThan(120_000);

	await hydrated(page, '/weight/new');
	await page.getByLabel('Weight (kg)').fill('81');
	const [date, time] = wall(Date.now() + 2 * 3_600_000, 'America/New_York');
	await when(page, date, time);
	await zoneElsewhere(page, 'Asia/Tokyo');
	await save(page);
	await expect(page.getByText('The time can’t be in the future.').first()).toBeVisible();
	expect(await instants(page, 'weights')).toEqual([at]);
});

test('one line names the zone of a page’s times where the browser is in another, or cannot say in which it is', async ({
	browser,
	page
}) => {
	test.setTimeout(180_000);
	const who = await freshMember(browser, page);
	await addMedication(page, 'Mounjaro (tirzepatide, injection)', '5 mg');
	// A dose due since yesterday, which Medications writes with its time.
	await hydrated(page, '/medications');
	await page.getByRole('link', { name: 'Set a schedule Mounjaro' }).click();
	await page.getByLabel('Starting').fill(new Date(madridDay(-1)).toISOString().slice(0, 10));
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByText(/^Due since/)).toBeVisible();
	const add = async (path: string, fill: () => Promise<void>) => {
		await hydrated(page, path);
		await fill();
		await save(page);
		await expect(page).not.toHaveURL(new RegExp('/new'));
	};
	await add('/weight/new', () => page.getByLabel('Weight (kg)').fill('80'));
	await add('/side-effects/new', () => page.getByRole('checkbox', { name: 'Nausea' }).check());
	await add('/intake/new?kind=protein', () => page.getByLabel('Amount (g)').fill('30'));

	const forms = ['/doses/new', '/weight/new', '/side-effects/new', '/intake/new?kind=protein'];
	const times = ['/', '/timeline', '/medications', '/weight', '/side-effects', '/intake', ...forms];
	const daysAlone = ['/level', '/insights', '/sites', '/notifications', '/profile'];
	for (const [timezoneId, javaScriptEnabled, lines] of [['Europe/Madrid', true, 0], ['America/New_York', true, 1], ['Europe/Madrid', false, 1]] as const) {
		const context = await browser.newContext({ timezoneId, javaScriptEnabled });
		const reader = await context.newPage();
		await signInMember(reader, who);
		await expect(reader.getByRole('heading', { level: 1, name: 'Home' })).toBeVisible();
		for (const path of [...times, ...daysAlone]) {
			await hydrated(reader, path);
			const expected = times.includes(path) ? lines : 0;
			await expect.soft(reader.getByText('Times are in Europe/Madrid', { exact: true }), `${path}, ${timezoneId}, JavaScript: ${javaScriptEnabled}`).toHaveCount(expected);
		}
		await context.close();
	}
});

test.describe('without JavaScript', () => {
	test.use({ javaScriptEnabled: false });

	test('a refused form keeps its zone', async ({ browser, page }) => {
		await freshMember(browser, page);
		await page.goto('/weight/new');
		await when(page, '2026-12-20', '09:00');
		await zoneElsewhere(page, 'America/New_York');
		await save(page);
		await expect(page.getByText('Enter a weight from 20 to 500 kg').first()).toBeVisible();
		await page.getByLabel('Weight (kg)').fill('80');
		await save(page);
		await expect(page).toHaveURL('/weight');
		expect(await instants(page, 'weights')).toEqual(['2026-12-20T08:00:00Z']);
	});

	test('a page without a zone is read in the profile’s; a zone that is none is refused', async ({
		browser,
		page,
		baseURL
	}) => {
		await freshMember(browser, page);
		const post = (zone?: string) =>
			page.request.post('/weight/new', {
				headers: { accept: 'text/html', origin: baseURL ?? '' },
				maxRedirects: 0,
				form: { weight: '80', weight_shown: 'kg', date: '2026-12-20', time: '09:00', note: '', ...(zone === undefined ? {} : { when_zone: zone }) }
			});
		for (const zone of ['Mars/Olympus', '+05:00', '']) {
			const res = await post(zone);
			expect(res.status(), zone).toBe(400);
			const html = await res.text();
			expect(html).toContain('Enter a date and a time');
			expect(html).not.toContain('Mars/Olympus');
		}
		expect(await instants(page, 'weights')).toEqual([]);
		expect((await post()).status()).toBe(303);
		expect(await instants(page, 'weights')).toEqual(['2026-12-20T08:00:00Z']);
	});
});
