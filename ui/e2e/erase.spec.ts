import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import { atProvider, openUserRow, person, roleGroup, signIn, ssoSigner, ssoSignIn } from './env';
import { addMedication, createMember, freshMember, signInMember, welcome } from './glp-setup';

const ERASED =
	'Everything you recorded was erased. Your account is still there; signing in again starts an empty record.';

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
	await expect(page).toHaveURL('/erased');
	await expect(page.getByText(ERASED, { exact: true })).toBeVisible();
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
	await expect(page.locator('body')).not.toContainText(who.username);
	await expect(page.getByRole('navigation')).toHaveCount(0);
	await page.getByRole('link', { name: 'Sign in' }).click();
	await expect(page).toHaveURL('/login');
	await signInMember(page, who);
	await expect(page.getByRole('heading', { level: 1, name: 'Welcome to glpbuddy' })).toBeVisible();
});

test('the page of an erased record leads a person who is signed in to Home', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	for (const path of ['/erased', '/erased?devices=1']) {
		await page.goto(path);
		await expect(page).toHaveURL('/');
		await expect(page.getByText('Ozempic').first()).toBeVisible();
	}
});

test('the page of an erased record says it when the other devices could not be signed out', async ({ page }) => {
	const devices = page.getByText('Your other devices may still be signed in.', { exact: true });
	await page.goto('/erased');
	await expect(page.getByText(ERASED, { exact: true })).toBeVisible();
	await expect(devices).toHaveCount(0);
	await page.goto('/erased?devices=1');
	await expect(page.getByText(ERASED, { exact: true })).toBeVisible();
	await expect(devices).toBeVisible();
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
});

test('erasing after a fresh single sign-on ends on the same page', async ({ page }) => {
	const who = ssoSigner(roleGroup('member'));
	await ssoSignIn(page, who);
	await welcome(page);
	await page.goto('/profile/erase');
	await page.getByLabel('Type your username to confirm').fill(who.username);
	await page.getByRole('button', { name: 'Erase everything I recorded' }).click();
	await atProvider(who);
	await page.getByRole('button', { name: 'Confirm with single sign-on' }).click();
	await expect(page).toHaveURL('/erased');
	await expect(page.getByText(ERASED, { exact: true })).toBeVisible();
	await page.goto('/profile');
	await expect(page).toHaveURL('/login?next=%2Fprofile');
});

test("the administrator erases a disabled person's record without seeing it", async ({ browser, page }) => {
	const who = await createMember(browser);
	const memberPage = await (await browser.newContext()).newPage();
	await signInMember(memberPage, who);
	await welcome(memberPage);
	await signIn(page, person);
	await page.goto('/admin/users');
	const row = await openUserRow(page, who.username);
	await row.getByRole('button', { name: `Disable ${who.username}` }).click();
	await expect(row.getByText('Disabled', { exact: true })).toBeVisible();
	await page.goto('/manage/erase');
	expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
	await page.getByRole('link', { name: `Erase ${who.username}’s record` }).click();
	await page.getByLabel('Type the username to confirm').fill(who.username);
	await page.getByRole('button', { name: 'Erase their record' }).click();
	await expect(page.getByText('Erased.')).toBeVisible();
});
