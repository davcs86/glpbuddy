import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import { person, signIn } from './env';
import { createMember, signInMember, welcome } from './glp-setup';

test('erasing needs the username typed, then signs out; the next sign-in starts afresh', async ({ browser, page }) => {
	const who = await createMember(browser);
	await signInMember(page, who);
	await welcome(page);
	await page.goto('/profile/erase');
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
	await page.getByLabel('Type your username to confirm').fill('someone-else');
	await page.getByRole('button', { name: 'Erase everything I recorded' }).click();
	await expect(page.getByText('That is not your username')).toBeVisible();
	await page.getByLabel('Type your username to confirm').fill(who.username);
	await page.getByRole('button', { name: 'Erase everything I recorded' }).click();
	await expect(page).toHaveURL(/\/login/);
	await signInMember(page, who);
	await expect(page.getByRole('heading', { level: 1, name: 'Welcome to glpbuddy' })).toBeVisible();
});

test("the administrator erases a disabled person's record without seeing it", async ({ browser, page }) => {
	const who = await createMember(browser);
	const memberPage = await (await browser.newContext()).newPage();
	await signInMember(memberPage, who);
	await welcome(memberPage);
	await signIn(page, person);
	await page.goto('/admin/users');
	const row = page.getByRole('row').filter({ hasText: who.username });
	await row.getByRole('button', { name: /Disable/ }).click();
	const dialog = page.getByRole('alertdialog');
	if (await dialog.isVisible()) await dialog.getByRole('button', { name: /Disable/ }).click();
	await page.goto('/manage/erase');
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
	await page.getByRole('link', { name: `Erase ${who.username}'s record` }).click();
	await page.getByLabel('Type the username to confirm').fill(who.username);
	await page.getByRole('button', { name: 'Erase their record' }).click();
	await expect(page.getByText('Erased.')).toBeVisible();
});
