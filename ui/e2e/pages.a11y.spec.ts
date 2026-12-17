import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { origin } from './env';
import { fakePush, setPermission } from './fake-push';
import { addMedication, freshMember, hydrated } from './glp-setup';
import { viewport, WIDTHS } from './views';

/** The controls under 44 × 44 px and the text under 12 px on the page, as the kit's targets.spec.ts measures them. */
function floor() {
	const hidden = (el: Element) => {
		if (!el.checkVisibility({ visibilityProperty: true, opacityProperty: true })) return true;
		for (let a: Element | null = el; a; a = a.parentElement) {
			const style = getComputedStyle(a);
			if (style.clip !== 'auto' && style.position === 'absolute') return true;
			if (style.clipPath === 'inset(50%)') return true;
		}
		const box = el.getBoundingClientRect();
		return box.width <= 1 && box.height <= 1;
	};
	const small: string[] = [];
	for (const el of document.body.querySelectorAll('a, button, input, select, textarea, summary, [role=button]')) {
		if (hidden(el) || (el instanceof HTMLInputElement && el.type === 'hidden')) continue;
		if (getComputedStyle(el).pointerEvents === 'none') continue;
		const label = el.closest('label');
		const labels = 'labels' in el ? (el.labels as NodeListOf<HTMLLabelElement> | null) : null;
		const box = (label && labels && [...labels].includes(label) ? label : el).getBoundingClientRect();
		if (box.width < 43.99 || box.height < 43.99)
			small.push(`${el.tagName} "${(el.getAttribute('aria-label') || el.textContent || '').trim().slice(0, 40)}"`);
	}
	const tiny: string[] = [];
	const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
	for (let node = walker.nextNode(); node; node = walker.nextNode()) {
		const el = node.parentElement;
		// A chart's tick labels are the one text allowed at 11 px (COMPONENTS §12).
		if (!(node.textContent ?? '').trim() || !el || hidden(el) || el.closest('[data-tick]')) continue;
		if (parseFloat(getComputedStyle(el).fontSize) < 11.99) tiny.push((node.textContent ?? '').trim().slice(0, 40));
	}
	return { small, tiny };
}

/** How far the page scrolls sideways, and the innermost elements past its right edge. */
const sideways = () => {
	const by = Math.max(0, document.scrollingElement!.scrollWidth - innerWidth);
	const past =
		by === 0
			? []
			: [...document.body.querySelectorAll('*')]
					.filter((el) => el.getBoundingClientRect().right > innerWidth + 0.5 && el.checkVisibility())
					.filter((el, _, all) => !all.some((o) => o !== el && el.contains(o)))
					.slice(0, 5)
					.map((el) => `<${el.tagName.toLowerCase()}> "${(el.textContent ?? '').trim().slice(0, 40)}"`);
	return { by, past };
};

/** Each path, at the three widths: axe, and at 390 px in the light theme the floor and no sideways scroll. */
async function checkPages(page: Page, theme: 'light' | 'dark', paths: string[]) {
	for (const path of paths) {
		for (const width of WIDTHS) {
			await page.setViewportSize(viewport(width));
			expect((await page.goto(path))?.status(), path).toBe(200);
			await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
			const { violations } = await new AxeBuilder({ page }).analyze();
			expect.soft(violations, `${path} at ${width} px`).toEqual([]);
			if (width !== 390 || theme !== 'light') continue;
			await page.evaluate(() => document.fonts.ready);
			expect.soft(await page.evaluate(floor), `${path}: targets and text`).toEqual({ small: [], tiny: [] });
			expect.soft(await page.evaluate(sideways), `${path}: sideways at 100 %`).toEqual({ by: 0, past: [] });
			await page.evaluate(() => (document.documentElement.style.fontSize = '200%'));
			expect.soft(await page.evaluate(sideways), `${path}: sideways at 200 %`).toEqual({ by: 0, past: [] });
		}
	}
}

// glpbuddy's own pages, each as a page in each state reached here, pass axe in both themes at the three widths, and
// at 390 px keep the design system's floor.
for (const theme of ['light', 'dark'] as const) {
	test.describe(`${theme} theme`, () => {
		test.use({ colorScheme: theme });

		test(`the medication, dose, schedule, site and timeline pages pass axe`, async ({ browser, context, page }) => {
			// Fifteen pages at three widths, with the record set up between them.
			test.setTimeout(60_000);
			await context.addCookies([{ name: 'tenantkit_theme', value: theme, url: origin }]);
			await freshMember(browser, page);
			const empty = ['/medications', '/sites', '/timeline', '/medications/new'];
			const check = (paths: string[]) => checkPages(page, theme, paths);
			await check(empty);
			await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
			await page.goto('/doses/new');
			await page.getByRole('button', { name: 'Save' }).click();
			await expect(page).toHaveURL('/timeline');
			const dose = await page.getByRole('link', { name: /Dose · Ozempic/ }).getAttribute('href');
			await page.goto('/medications');
			const med = await page.getByRole('link', { name: 'Edit Ozempic' }).getAttribute('href');
			await check(['/', '/medications', med ?? '', '/doses/new', dose ?? '', '/sites', '/timeline']);
			// A schedule from two days ago: the dose just logged settles that day's dose late, and asks.
			const schedule = `${med}/schedule`;
			await check([schedule]);
			await page.goto(schedule);
			const twoDaysAgo = new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(
				Date.now() - 2 * 86_400_000
			);
			await page.getByLabel('Starting').fill(twoDaysAgo);
			await page.getByLabel('At', { exact: true }).fill('09:00');
			await page.getByRole('button', { name: 'Save' }).click();
			await expect(page).toHaveURL('/medications');
			await page.goto('/');
			const skip = await page.getByRole('link', { name: 'Skip this dose' }).getAttribute('href');
			await check([schedule, skip ?? '', `${dose}/question`, '/']);
		});

		test(`the weight pages pass axe`, async ({ browser, context, page }) => {
			await context.addCookies([{ name: 'tenantkit_theme', value: theme, url: origin }]);
			await freshMember(browser, page);
			const check = (paths: string[]) => checkPages(page, theme, paths);
			await check(['/weight', '/weight/new']);
			// One entry (a sentence, no chart), then three on three days with a goal and a height.
			const weigh = async (kg: string, days: number) => {
				await page.goto('/weight/new');
				await page.getByLabel('Weight (kg)').fill(kg);
				await page
					.getByLabel('Date')
					.fill(new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(Date.now() + days * 86_400_000));
				await page.getByLabel('Time').fill('08:00');
				await page.getByRole('button', { name: 'Save' }).click();
				await expect(page).toHaveURL('/weight');
			};
			await weigh('80.4', -3);
			await check(['/weight']);
			await weigh('80', -2);
			await weigh('79.6', -1);
			await page.goto('/profile');
			await page.getByLabel('Height (cm)').fill('175');
			await page.getByLabel('Goal weight (kg)').fill('75');
			await page.getByRole('button', { name: 'Save' }).click();
			await expect(page.getByText('Saved')).toBeVisible();
			await page.goto('/weight');
			const weight = await page.getByRole('link', { name: /79\.6 kg$/ }).getAttribute('href');
			await check(['/weight', weight ?? '', '/profile', '/timeline', '/']);
		});

		test(`the maintenance pages pass axe`, async ({ browser, context, page }) => {
			await context.addCookies([{ name: 'tenantkit_theme', value: theme, url: origin }]);
			await freshMember(browser, page);
			const check = (paths: string[]) => checkPages(page, theme, paths);
			// Off, then on.
			await check(['/profile', '/profile/maintenance']);
			await page.goto('/profile/maintenance');
			await page.getByLabel('Centre (kg)').fill('80');
			await page.getByRole('button', { name: 'Turn on' }).click();
			await expect(page).toHaveURL('/profile');
			await check(['/profile', '/profile/maintenance', '/profile/maintenance/off']);
			// Weights and a goal, then the weight page and Home in maintenance.
			for (const [kg, day] of [['81', -3], ['80.5', -2], ['83', -1]] as const) {
				await page.goto('/weight/new');
				await page.getByLabel('Weight (kg)').fill(kg);
				await page
					.getByLabel('Date')
					.fill(new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(Date.now() + day * 86_400_000));
				await page.getByLabel('Time').fill('08:00');
				await page.getByRole('button', { name: 'Save' }).click();
				await expect(page).toHaveURL('/weight');
			}
			await check(['/weight', '/']);
		});

		test(`the weight page with the maintenance offer passes axe`, async ({ browser, context, page }) => {
			await context.addCookies([{ name: 'tenantkit_theme', value: theme, url: origin }]);
			await freshMember(browser, page);
			for (const [kg, day] of [['82', -31], ['79', -1]] as const) {
				await page.goto('/weight/new');
				await page.getByLabel('Weight (kg)').fill(kg);
				await page
					.getByLabel('Date')
					.fill(new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(Date.now() + day * 86_400_000));
				await page.getByLabel('Time').fill('08:00');
				await page.getByRole('button', { name: 'Save' }).click();
				await expect(page).toHaveURL('/weight');
			}
			await page.goto('/profile');
			await page.getByLabel('Goal weight (kg)').fill('80');
			await page.getByRole('button', { name: 'Save' }).click();
			await expect(page.getByText('Saved')).toBeVisible();
			await page.goto('/weight');
			await expect(page.getByRole('button', { name: 'Not now' })).toBeVisible();
			await checkPages(page, theme, ['/weight']);
		});

		test(`the side-effect pages pass axe`, async ({ browser, context, page }) => {
			test.setTimeout(60_000);
			await context.addCookies([{ name: 'tenantkit_theme', value: theme, url: origin }]);
			await freshMember(browser, page);
			const check = (paths: string[]) => checkPages(page, theme, paths);
			// Nothing yet, then the names with and without names, then entries.
			await check(['/side-effects', '/side-effects/new', '/side-effects/names']);
			await page.goto('/side-effects/names');
			await page.getByLabel('New name').fill('Brain fog');
			await page.getByRole('button', { name: 'Add', exact: true }).click();
			await expect(page.getByRole('textbox', { name: 'Name: Brain fog' })).toBeVisible();
			await check(['/side-effects/names']);
			await page.goto('/side-effects/new');
			await page.getByRole('checkbox', { name: 'Nausea', exact: true }).check();
			await page.getByRole('checkbox', { name: 'Brain fog', exact: true }).check();
			await page.getByRole('radio', { name: 'Mild' }).check();
			await page.getByRole('button', { name: 'Save' }).click();
			await expect(page).toHaveURL('/side-effects');
			const entry = await page.getByRole('link', { name: /Nausea · mild$/ }).getAttribute('href');
			await check(['/side-effects', entry ?? '', '/timeline']);
		});

		test(`the intake pages pass axe`, async ({ browser, context, page }) => {
			test.setTimeout(60_000);
			await context.addCookies([{ name: 'tenantkit_theme', value: theme, url: origin }]);
			await freshMember(browser, page);
			const check = (paths: string[]) => checkPages(page, theme, paths);
			// Nothing yet, then entries, then targets.
			await check(['/intake', '/intake/new?kind=water']);
			await page.goto('/intake/new?kind=protein');
			await page.getByLabel('Amount (g)').fill('30');
			await page.getByRole('button', { name: 'Save' }).click();
			await expect(page).toHaveURL('/intake');
			await page.getByRole('button', { name: '+250 ml' }).click();
			await expect(page.getByText('Water 250 ml', { exact: true }).first()).toBeVisible();
			await page.goto('/profile');
			await page.getByLabel('Protein (g)').fill('120');
			await page.getByLabel('Calories (kcal)').fill('1800');
			await page.getByLabel('Water (ml)').fill('2000');
			await page.getByRole('button', { name: 'Save' }).click();
			await expect(page.getByText('Saved')).toBeVisible();
			await page.goto('/intake');
			const entry = await page.getByRole('link', { name: /Protein 30 g$/ }).getAttribute('href');
			await check(['/intake', entry ?? '', '/profile', '/', '/timeline']);
		});

		test(`the insights page passes axe`, async ({ browser, context, page }) => {
			test.setTimeout(90_000);
			await context.addCookies([{ name: 'tenantkit_theme', value: theme, url: origin }]);
			await freshMember(browser, page);
			const check = (paths: string[]) => checkPages(page, theme, paths);
			// Empty, then with an amount change, a weight, a side effect and an intake, then each range.
			await check(['/insights']);
			await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
			const day = (days: number) =>
				new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(Date.now() + days * 86_400_000);
			for (const [amount, days] of [['0.25', -20], ['0.25', -13], ['0.5', -6]] as const) {
				await page.goto('/doses/new');
				await page.getByLabel('Amount').fill(amount);
				await page.getByLabel('Date').fill(day(days));
				await page.getByLabel('Time').fill('09:00');
				await page.getByRole('button', { name: 'Save' }).click();
				await expect(page).toHaveURL('/timeline');
			}
			for (const [kg, days] of [['82', -19], ['81', -5]] as const) {
				await page.goto('/weight/new');
				await page.getByLabel('Weight (kg)').fill(kg);
				await page.getByLabel('Date').fill(day(days));
				await page.getByLabel('Time').fill('08:00');
				await page.getByRole('button', { name: 'Save' }).click();
				await expect(page).toHaveURL('/weight');
			}
			await page.goto('/side-effects/new');
			await page.getByRole('checkbox', { name: 'Nausea', exact: true }).check();
			await page.getByLabel('Date').fill(day(-10));
			await page.getByRole('button', { name: 'Save' }).click();
			await expect(page).toHaveURL('/side-effects');
			await page.goto('/intake/new?kind=protein');
			await page.getByLabel('Amount (g)').fill('30');
			await page.getByRole('button', { name: 'Save' }).click();
			await expect(page).toHaveURL('/intake');
			const custom = `/insights?range=custom&from=${day(-30)}&to=${day(-1)}`;
			await check(['/insights', '/insights?range=start', custom, '/insights?range=custom&from=2026-02-01&to=2026-01-01']);
		});

		test(`the export page passes axe`, async ({ browser, context, page }) => {
			test.setTimeout(60_000);
			await context.addCookies([{ name: 'tenantkit_theme', value: theme, url: origin }]);
			await freshMember(browser, page);
			await checkPages(page, theme, ['/export', '/export?pdf=too_long', '/export?pdf=running', '/export?data=failed']);
		});

		test(`the recap page passes axe`, async ({ browser, context, page }) => {
			test.setTimeout(90_000);
			await context.addCookies([{ name: 'tenantkit_theme', value: theme, url: origin }]);
			await freshMember(browser, page);
			const check = (paths: string[]) => checkPages(page, theme, paths);
			const day = (days: number) =>
				new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(Date.now() + days * 86_400_000);
			// Too little, then a dose and a weight, then with maintenance on.
			await check(['/recap', '/recap?pdf=running']);
			await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
			for (const days of [-14, -7, -2]) {
				await page.goto('/doses/new');
				await page.getByLabel('Amount').fill('0.25');
				await page.getByLabel('Date').fill(day(days));
				await page.getByLabel('Time').fill('09:00');
				await page.getByRole('button', { name: 'Save' }).click();
				await expect(page).toHaveURL('/timeline');
			}
			await page.goto('/weight/new');
			await page.getByLabel('Weight (kg)').fill('80');
			await page.getByLabel('Date').fill(day(-1));
			await page.getByLabel('Time').fill('08:00');
			await page.getByRole('button', { name: 'Save' }).click();
			await expect(page).toHaveURL('/weight');
			await check(['/recap']);
			await page.goto('/profile/maintenance');
			await page.getByLabel('Centre (kg)').fill('80');
			await page.getByRole('button', { name: 'Turn on' }).click();
			await expect(page).toHaveURL('/profile');
			await check(['/recap']);
		});

		test(`the notifications page passes axe`, async ({ browser, context, page }) => {
			test.setTimeout(60_000);
			await context.addCookies([{ name: 'tenantkit_theme', value: theme, url: origin }]);
			await fakePush(context);
			await freshMember(browser, page);
			const check = (paths: string[]) => checkPages(page, theme, paths);
			// Off, then on with a device, then ntfy on, then blocked by the browser.
			await check(['/notifications']);
			await hydrated(page, '/notifications');
			await page.getByRole('button', { name: 'Turn on reminders on this device' }).click();
			await expect(page.getByText('On · ', { exact: false }).first()).toBeVisible();
			await check(['/notifications']);
			await hydrated(page, '/notifications');
			await page.getByRole('region', { name: 'ntfy', exact: true }).getByRole('button', { name: 'Turn on' }).click();
			await expect(page.getByText(/^On: server /)).toBeVisible();
			await check(['/notifications']);
			await setPermission(page, 'denied');
			await check(['/notifications']);
		});

		test(`the level pages pass axe`, async ({ browser, context, page }) => {
			test.setTimeout(60_000);
			await context.addCookies([{ name: 'tenantkit_theme', value: theme, url: origin }]);
			await freshMember(browser, page);
			const check = (paths: string[]) => checkPages(page, theme, paths);
			// No medication, then one curve, then two medications in different units (the percentage axis).
			await check(['/level']);
			const dose = async (amount: string, days: number, medication?: string) => {
				await page.goto('/doses/new');
				if (medication) await page.getByRole('radio', { name: medication }).check();
				await page.getByLabel('Amount').fill(amount);
				await page
					.getByLabel('Date')
					.fill(new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(Date.now() + days * 86_400_000));
				await page.getByLabel('Time').fill('09:00');
				await page.getByRole('button', { name: 'Save' }).click();
				await expect(page).toHaveURL('/timeline');
			};
			await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
			await dose('0.25', -5);
			await check(['/level', '/']);
			await page.goto('/medications/new');
			await page.getByRole('radio', { name: 'Something else' }).check();
			await page.getByLabel('Name', { exact: true }).fill('My pen');
			await page.getByRole('radio', { name: 'Injection', exact: true }).check();
			await page.getByRole('radio', { name: 'units' }).check();
			await page.getByLabel('Half-life, in hours').fill('24');
			await page.getByLabel('Time to peak, in hours').fill('6');
			await page.getByRole('button', { name: 'Save' }).click();
			await expect(page).toHaveURL('/medications');
			await dose('20', -1, 'My pen');
			await check(['/level', '/']);
			// Side effects on: a marker on the Ozempic curve, the list and the thirds table.
			await page.goto('/side-effects/new');
			await page.getByRole('checkbox', { name: 'Nausea', exact: true }).check();
			await page
				.getByLabel('Date')
				.fill(new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(Date.now() - 4 * 86_400_000));
			await page.getByLabel('Time').fill('10:00');
			await page.getByRole('button', { name: 'Save' }).click();
			await expect(page).toHaveURL('/side-effects');
			await page.goto('/level?effects=1');
			await expect(page.locator('[data-marker]')).toHaveCount(1);
			await check(['/level?effects=1']);
		});
	});
}
