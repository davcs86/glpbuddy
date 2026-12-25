import { randomBytes } from 'node:crypto';
import { expect, type Browser, type Locator, type Page } from '@playwright/test';
import { person, signIn } from './env';

/** A fresh member of glpbuddy, created by the run's administrator through the kit's Add user page. */
export async function createMember(browser: Browser): Promise<{ username: string; password: string }> {
	const who = { username: `glp-${randomBytes(4).toString('hex')}`, password: randomBytes(12).toString('hex') };
	const context = await browser.newContext();
	const page = await context.newPage();
	await signIn(page, person);
	await page.goto('/admin/users/new');
	await page.getByLabel('Username').fill(who.username);
	await page.getByLabel('Password', { exact: true }).fill(who.password);
	await page.getByLabel('Repeat the password').fill(who.password);
	await page.getByRole('checkbox', { name: 'member' }).check();
	await page.getByRole('button', { name: 'Add user' }).click();
	// Without JavaScript the list itself says that the account was added.
	await expect(page).toHaveURL(/\/admin\/users(\?saved=added)?$/);
	await context.close();
	return who;
}

/** Signs who in; a person without a profile sees the welcome form on Home. */
export async function signInMember(page: Page, who: { username: string; password: string }) {
	await page.goto('/login');
	await page.getByLabel('Username').fill(who.username);
	await page.getByLabel('Password').fill(who.password);
	await page.getByRole('button', { name: 'Sign in', exact: true }).click();
}

/** Completes the welcome form on Home with the given time zone. */
export async function welcome(page: Page, zone = 'Europe/Madrid', name = 'Sam') {
	await expect(page).toHaveURL('/');
	await expect(page.getByRole('heading', { level: 1, name: 'Welcome to glpbuddy' })).toBeVisible();
	await page.getByLabel('Display name').fill(name);
	await page.getByLabel('Time zone').selectOption(zone);
	await page.getByRole('button', { name: 'Start' }).click();
	await expect(page.getByRole('heading', { level: 1, name: 'Home' })).toBeVisible();
}

/** A signed-in member with a profile, on Home. */
export async function freshMember(browser: Browser, page: Page) {
	const who = await createMember(browser);
	await signInMember(page, who);
	await welcome(page);
	return who;
}

/** Adds a catalogue medication on its own page: choice is its row's name, strength one of its strengths' names. */
export async function addMedication(page: Page, choice: string, strength?: string) {
	await page.goto('/medications/new');
	await page.getByRole('radio', { name: choice, exact: true }).check();
	if (strength) await page.getByRole('radio', { name: strength, exact: true }).check();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/medications');
}

/** Noon UTC of the Madrid calendar day days from today: in Madrid it is that date at any hour and across DST. */
export function madridDay(days: number): number {
	const [y, m, d] = new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid' }).format(Date.now()).split('-').map(Number);
	return Date.UTC(y, m - 1, d + days, 12);
}

/** Opens a page and waits for it to hydrate, so a click on a data-drawer link opens its sheet. */
export async function hydrated(page: Page, path: string) {
	await page.goto(path);
	await page.waitForLoadState('networkidle');
}

/** The words of the element that break inside themselves, at a width and a text size in percent. */
export async function brokenWords(page: Page, el: Locator, width: number, size: number): Promise<string[]> {
	await page.setViewportSize({ width, height: 800 });
	await page.evaluate((percent) => (document.documentElement.style.fontSize = `${percent}%`), size);
	return el.evaluate((root) => {
		const words = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
		const broken: string[] = [];
		for (let node = words.nextNode(); node; node = words.nextNode()) {
			for (const word of node.textContent!.matchAll(/\S+/g)) {
				const range = document.createRange();
				range.setStart(node, word.index);
				range.setEnd(node, word.index + word[0].length);
				if (new Set([...range.getClientRects()].map((r) => Math.round(r.top))).size > 1) broken.push(word[0]);
			}
		}
		return broken;
	});
}
