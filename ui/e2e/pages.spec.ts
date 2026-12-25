import { expect, test, type Page } from '@playwright/test';
import { person, signIn } from './env';
import { addMedication, freshMember, hydrated, madridDay } from './glp-setup';

// What the pages share: one block at a desktop width, and a next step where nothing is recorded yet.

const h1 = (page: Page) => page.getByRole('heading', { level: 1 });
const edge = async (page: Page) => Math.round((await h1(page).boundingBox())?.x ?? -1);

test('every page starts at one left edge from 1280 px', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Mounjaro (tirzepatide, injection)');
	await page.setViewportSize({ width: 1280, height: 900 });
	await page.goto('/weight');
	const at = await edge(page);
	const paths = ['/', '/timeline', '/insights', '/medications', '/sites', '/level', '/side-effects', '/side-effects/names'];
	for (const path of [...paths, '/intake', '/recap', '/export', '/notifications', '/profile', '/profile/erase']) {
		await page.goto(path);
		expect(await edge(page), path).toBe(at);
	}
});

test('the pages of an administrator start there too', async ({ page }) => {
	await page.setViewportSize({ width: 1280, height: 900 });
	await signIn(page, person);
	const main = await page.getByRole('main').boundingBox();
	const left = Math.round((main?.x ?? 0) + ((main?.width ?? 0) - 920) / 2);
	for (const path of ['/', '/manage/erase']) {
		await page.goto(path);
		expect(await edge(page), path).toBe(left);
	}
	const erase = page.getByRole('navigation', { name: 'Primary' }).getByRole('link', { name: 'Erase a record' });
	await expect(erase.locator('svg')).toBeVisible();
});

test('the menu stands in its order, each entry with its icon and the name of its page', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.setViewportSize({ width: 1280, height: 900 });
	await page.goto('/');
	const nav = page.getByRole('navigation', { name: 'Primary' });
	const own = ['Home', 'Timeline', 'Insights', 'Medications', 'Injection sites', 'Weight', 'Estimated level', 'Side effects'];
	own.push('Intake', 'Your recap', 'Export', 'Notifications', 'Profile');
	for (const name of own) await expect(nav.getByRole('link', { name, exact: true }).locator('svg'), name).toBeVisible();
	// The first link is the app's name.
	const names = (await nav.getByRole('link').allTextContents()).map((t) => t.trim());
	expect(names.slice(1)).toEqual([...own, 'Account']);
	await expect(nav.getByRole('link', { name: 'Level', exact: true })).toHaveCount(0);

	await page.setViewportSize({ width: 390, height: 844 });
	await expect(nav.getByRole('link', { name: 'Home', exact: true }).locator('svg')).toBeVisible();
});

test('an administrator has Home and Users in the tab bar and in the side navigation', async ({ page }) => {
	await signIn(page, person);
	const nav = page.getByRole('navigation', { name: 'Primary' });
	await page.setViewportSize({ width: 390, height: 844 });
	await page.goto('/manage/erase');
	await expect(nav.filter({ visible: true }).locator('a, button').filter({ visible: true })).toHaveText([
		'Home',
		'Users',
		'More'
	]);
	await nav.getByRole('link', { name: 'Users', exact: true }).click();
	await expect(page).toHaveURL('/admin/users');
	await nav.getByRole('link', { name: 'Home', exact: true }).click();
	await expect(page).toHaveURL('/');
	await page.setViewportSize({ width: 1280, height: 900 });
	await expect(nav.getByRole('link', { name: 'Home', exact: true })).toBeVisible();
	await expect(nav.getByRole('link', { name: 'Users', exact: true })).toBeVisible();
	await expect(nav.getByRole('link', { name: 'Timeline' })).toHaveCount(0);
});

test('a role says what it allows, on Roles and where it is given', async ({ page }) => {
	const says = {
		admin: 'Manages accounts, can erase a disabled person’s record, and sees nobody’s records',
		member: 'Keeps their own record and sees nobody else’s'
	};
	await signIn(page, person);
	await page.goto('/admin/roles');
	for (const line of Object.values(says)) await expect(page.getByText(line, { exact: true })).toBeVisible();
	await page.goto('/admin/users/new');
	for (const [role, line] of Object.entries(says))
		await expect(page.getByRole('checkbox', { name: role, exact: true })).toHaveAccessibleDescription(line);
});

test('Home has two columns from 1280 px and one below, in the order of its page spec', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Mounjaro (tirzepatide, injection)');
	await hydrated(page, '/intake');
	await page.getByRole('button', { name: '+250 ml' }).click();
	await expect(page.getByText('Water added')).toBeVisible();
	await page.goto('/');
	const names = ['Next dose', 'Suggested site', 'Weight', 'Today', 'Latest entries'];
	await expect(page.getByRole('heading', { level: 2 })).toHaveText(names);
	const box = async (name: string) => {
		const card = page.getByRole('heading', { level: 2, name, exact: true }).locator('xpath=../..');
		return (await card.boundingBox()) ?? { x: -1, y: -1, width: 0, height: 0 };
	};

	await page.setViewportSize({ width: 1280, height: 900 });
	const [next, site, weight, today, latest] = [await box(names[0]), await box(names[1]), await box(names[2]), await box(names[3]), await box(names[4])];
	for (const left of [site, latest]) expect(left.x).toBe(next.x);
	expect(weight.x).toBe(next.x + next.width + 24);
	expect(today.x).toBe(weight.x);
	expect(weight.y).toBe(next.y);
	// Neither column opens a hole in the other.
	expect(Math.round(site.y - next.y - next.height)).toBe(18);
	expect(Math.round(latest.y - site.y - site.height)).toBe(18);
	expect(Math.round(today.y - weight.y - weight.height)).toBe(18);

	await page.setViewportSize({ width: 390, height: 844 });
	let bottom = 0;
	for (const name of names) {
		const b = await box(name);
		expect(b.x, name).toBe(16);
		expect(b.y, name).toBeGreaterThan(bottom);
		bottom = b.y;
	}
});

/** The grids whose columns take more than the grid's own width, by their first words. Runs in the page. */
const wide = () =>
	[...document.querySelectorAll('main *')].flatMap((el) => {
		const { display, gridTemplateColumns, columnGap, paddingLeft, paddingRight } = getComputedStyle(el);
		const columns = gridTemplateColumns.split(' ').map(parseFloat);
		if (display !== 'grid' || columns.some(Number.isNaN) || !el.checkVisibility()) return [];
		const taken = columns.reduce((sum, width) => sum + width) + (columns.length - 1) * (parseFloat(columnGap) || 0);
		const over = taken - (el.clientWidth - parseFloat(paddingLeft) - parseFloat(paddingRight));
		return over > 0.5 ? [`${Math.round(over)} px: ${(el.textContent ?? '').replace(/\s+/g, ' ').trim().slice(0, 40)}`] : [];
	});

test('at 200 % text on a phone of 360 px no field or button leaves its card, and no time touches the arrow of its row', async ({
	browser,
	page
}) => {
	test.setTimeout(120_000);
	await freshMember(browser, page);
	await page.setViewportSize({ width: 360, height: 1400 });
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	const edit = (await page.getByRole('link', { name: 'Delete Ozempic' }).getAttribute('href')) ?? '';
	const yesterday = new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(madridDay(-1));
	await page.goto(`${edit}/schedule`);
	await page.getByLabel('Starting').fill(yesterday);
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/medications');
	await page.goto('/');
	const skip = (await page.getByRole('link', { name: 'Skip this dose' }).getAttribute('href')) ?? '';
	const larger = () => page.evaluate(() => (document.documentElement.style.fontSize = '200%'));
	const forms = [skip, edit, `${edit}/schedule`, '/doses/new', '/weight/new', '/side-effects/new', '/intake/new?kind=water'];
	const pages = ['/', '/profile', '/profile/maintenance', '/export', '/recap', '/timeline?range=custom', '/insights?range=custom'];
	for (const path of [...forms, ...pages]) {
		expect((await page.goto(path))?.status(), path).toBe(200);
		await larger();
		expect.soft(await page.evaluate(wide), path).toEqual([]);
		expect.soft(await page.evaluate(() => document.documentElement.scrollWidth - innerWidth), `${path}: past the edge`).toBe(0);
	}

	await hydrated(page, '/doses/new');
	await page.getByLabel('Date').fill(yesterday);
	await page.getByLabel('Time').fill('09:00');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL(/\/timeline$|\/question$/);
	await page.goto('/');
	await larger();
	const gap = await page.getByRole('link', { name: /^Yesterday 09:00/ }).evaluate((row) => {
		const time = document.createRange();
		time.selectNodeContents(row.querySelector('span')!);
		return row.querySelector('svg')!.getBoundingClientRect().left - time.getBoundingClientRect().right;
	});
	expect(gap).toBeGreaterThanOrEqual(0);
});

test('an empty page names the next step', async ({ browser, page }) => {
	await freshMember(browser, page);
	const main = page.getByRole('main');
	await page.goto('/timeline');
	await expect(main.getByText('Nothing logged yet')).toBeVisible();
	await expect(main.getByRole('link', { name: 'Add medication' })).toHaveAttribute('href', '/medications/new');
	await expect(main.getByRole('navigation', { name: 'Range' })).toHaveCount(0);
	await expect(main.getByRole('group', { name: 'Show' })).toHaveCount(0);

	await page.goto('/recap');
	await expect(main.getByText('Log a dose and a weight to see your recap.')).toBeVisible();
	await expect(main.getByRole('link', { name: 'Add medication' })).toBeVisible();
	await expect(main.getByRole('link', { name: 'Add weight' })).toBeVisible();

	await hydrated(page, '/sites');
	await expect(main.getByText('You have no injections')).toBeVisible();
	await main.getByRole('link', { name: 'Add medication' }).click();
	await expect(page.getByRole('dialog', { name: 'Add medication' })).toBeVisible();

	await addMedication(page, 'Mounjaro (tirzepatide, injection)');
	await page.goto('/timeline');
	await expect(main.getByRole('link', { name: 'Log dose' })).toHaveCount(1);
	await expect(main.getByRole('link', { name: 'Log dose' })).toHaveAttribute('href', '/doses/new');
	await hydrated(page, '/recap');
	await main.getByRole('link', { name: 'Log dose' }).click();
	await expect(page.getByRole('dialog', { name: 'Log dose' })).toBeVisible();
});

test('with only archived medications the card does not say "yet"', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/medications');
	await expect(page.getByText('No medications yet.')).toBeVisible();
	await addMedication(page, 'Mounjaro (tirzepatide, injection)');
	await hydrated(page, '/doses/new');
	await page.getByLabel('Amount').fill('2.5');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/timeline');
	await hydrated(page, '/medications');
	await page.getByRole('link', { name: 'Archive Mounjaro' }).click();
	const sheet = page.getByRole('dialog', { name: 'Archive medication' });
	await sheet.getByRole('button', { name: 'Archive', exact: true }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByText('No active medications.')).toBeVisible();
	await expect(page.getByText('No medications yet.')).toHaveCount(0);
});

test('the range control stands on one line at 390 px, and no name in it breaks at 320 px', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await page.goto('/doses/new');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/timeline');
	await page.goto('/weight/new');
	await page.getByLabel('Weight (kg)').fill('80');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/weight');
	await page.goto('/side-effects/new');
	await page.getByRole('checkbox', { name: 'Nausea', exact: true }).check();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/side-effects');
	for (const path of ['/weight', '/level', '/insights', '/timeline', '/side-effects']) {
		await page.goto(path);
		const range = page.getByRole('main').getByRole('navigation', { name: 'Range' });
		const boxes = () =>
			range.getByRole('link').evaluateAll((all) =>
				all.map((a) => {
					const { y, width, height } = a.getBoundingClientRect();
					return { y: Math.round(y), small: width < 44, height };
				})
			);
		await page.setViewportSize({ width: 390, height: 844 });
		const wide = await boxes();
		expect(new Set(wide.map((b) => b.y)).size, path).toBe(1);
		await page.setViewportSize({ width: 320, height: 844 });
		for (const b of [...wide, ...(await boxes())]) expect(b, path).toMatchObject({ small: false, height: 44 });
	}
});

test('erasing offers a copy first, in every state', async ({ browser, page }) => {
	await freshMember(browser, page);
	await page.goto('/profile/erase');
	await expect(page.getByText('Want a copy first?')).toBeVisible();
	await expect(page.getByRole('link', { name: 'Export my data' })).toHaveAttribute('href', '/export');
	await page.getByLabel('Type your username to confirm').fill('somebody else');
	await page.getByRole('button', { name: 'Erase everything I recorded' }).click();
	await expect(page.getByRole('link', { name: 'Export my data' })).toBeVisible();
});

test('a dot on Injection sites never starts a line of its own', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Mounjaro (tirzepatide, injection)');
	await page.goto('/sites');
	const row = page.getByRole('paragraph').filter({ hasText: 'Back of left upper arm' });
	const top = async (text: string) => (await row.getByText(text, { exact: true }).boundingBox())?.y ?? -1;
	await page.setViewportSize({ width: 390, height: 844 });
	await expect(row.getByText('·', { exact: true })).toBeHidden();
	expect(await top('not used yet')).toBeGreaterThan(await top('Back of left upper arm'));
	await page.setViewportSize({ width: 768, height: 900 });
	await expect(row.getByText('·', { exact: true })).toBeVisible();
	expect(await top('not used yet')).toBe(await top('Back of left upper arm'));
});
