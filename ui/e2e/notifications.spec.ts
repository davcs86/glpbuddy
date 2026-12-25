import { expect, test, type Page } from '@playwright/test';
import { dayLabel } from '@hom3lab/tenant-kit-ui/dates';
import { fakePush, givenKey, heldKey, unsubscribed } from './fake-push';
import { brokenWords, freshMember, hydrated, signInMember } from './glp-setup';

// The Notifications page, with the browser's PushManager replaced by a fake (fake-push.ts).
const FIXED = 'A reminder says "Dose due" and nothing more. It never shows a medication or an amount.';
const NO_BROWSER = "This browser can’t show reminders. Due doses still show on Home.";
const IOS = 'Add glpbuddy to your Home Screen first, then open it from there and turn reminders on.';
const BLOCKED = "Notifications are blocked for this site. Allow them in your browser’s site settings, then reload this page.";
const NO_DEVICE = 'No device has reminders on.';
const SCHEDULE = "Which doses remind you is set on each medication’s schedule.";
const NTFY = 'ntfy is a separate app that can show the same reminder. Anyone who has the topic can see it.';
const NEW_TOPIC = 'After a new topic, subscribe to it in the ntfy app. The old one gets no more reminders.';
const IPHONE_UA =
	'Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1';
const MAC_UA =
	'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Safari/605.1.15';
const today = () => dayLabel(Date.now(), Date.now(), 'Europe/Madrid');

const region = (page: Page, name: string) => page.getByRole('region', { name, exact: true });
const turnOn = (page: Page) => page.getByRole('button', { name: 'Turn on reminders on this device' });

async function open(page: Page) {
	await hydrated(page, '/notifications');
	await expect(page.getByRole('heading', { level: 1, name: 'Notifications' })).toBeVisible();
}

test('a member turns reminders on and off on this device', async ({ browser, context, page }) => {
	await fakePush(context);
	await freshMember(browser, page);
	await open(page);
	const device = region(page, 'This device');
	await expect(device.getByText('Off', { exact: true })).toBeVisible();
	await expect(page.getByText(FIXED, { exact: true })).toBeVisible();
	await expect(region(page, 'Your devices').getByText(NO_DEVICE)).toBeVisible();

	await turnOn(page).click();
	await expect(device.getByText('On · Chrome on Linux', { exact: true })).toBeVisible();
	await expect(page.getByText('Reminders on for this device')).toBeVisible();
	await expect(region(page, 'Your devices').getByText(`Chrome on Linux · added ${today()} · This device`, { exact: true })).toBeVisible();
	const key = await givenKey(page);
	expect(Buffer.from(key ?? '', 'base64url')).toHaveLength(65);
	expect(await heldKey(page)).toBe(key);

	// The cookie that names this device: HttpOnly, Lax, this page's path, about 400 days.
	const cookie = (await page.context().cookies()).find((c) => c.name === 'glpbuddy_push_device');
	expect(cookie).toMatchObject({ httpOnly: true, sameSite: 'Lax', path: '/notifications' });
	const days = ((cookie?.expires ?? 0) - Date.now() / 1000) / 86400;
	expect(days).toBeGreaterThan(399);
	expect(days).toBeLessThan(401);

	await device.getByRole('button', { name: 'Turn off' }).click();
	await expect(device.getByText('Off', { exact: true })).toBeVisible();
	await expect(page.getByText('Reminders off for this device')).toBeVisible();
	await expect(region(page, 'Your devices').getByText(NO_DEVICE)).toBeVisible();
	// The browser's subscription is left for anyone else on this browser; only this person's row goes.
	expect(await unsubscribed(page)).toBe(0);
	expect(await heldKey(page)).toBe(key);
	expect((await page.context().cookies()).find((c) => c.name === 'glpbuddy_push_device')).toBeUndefined();

	await page.reload();
	await expect(device.getByText('Off', { exact: true })).toBeVisible();
	await turnOn(page).click();
	await expect(device.getByText('On · Chrome on Linux', { exact: true })).toBeVisible();
	await expect(region(page, 'Your devices').getByRole('listitem')).toHaveCount(1);
	expect(await unsubscribed(page)).toBe(0);
});

test('Remove takes a device off the list', async ({ browser, context, page }) => {
	await fakePush(context);
	await freshMember(browser, page);
	await open(page);
	await turnOn(page).click();
	await expect(region(page, 'This device').getByText('On · Chrome on Linux')).toBeVisible();
	await region(page, 'Your devices').getByRole('button', { name: 'Remove Chrome on Linux' }).click();
	await expect(page.getByText('Device removed')).toBeVisible();
	await expect(region(page, 'Your devices').getByText(NO_DEVICE)).toBeVisible();
	await expect(region(page, 'This device').getByText('Off', { exact: true })).toBeVisible();
});

test('the list marks this device, and Remove stands at the end of every row', async ({ browser, context, page }) => {
	await fakePush(context);
	const who = await freshMember(browser, page);
	const other = await browser.newContext({ userAgent: MAC_UA });
	await fakePush(other);
	const second = await other.newPage();
	await signInMember(second, who);
	await expect(second.getByRole('heading', { level: 1, name: 'Home' })).toBeVisible();
	await open(second);
	await turnOn(second).click();
	await expect(second.getByText('Reminders on for this device')).toBeVisible();
	await other.close();

	await open(page);
	await turnOn(page).click();
	const rows = region(page, 'Your devices').getByRole('listitem');
	await expect(rows).toHaveCount(2);
	await expect(rows.filter({ hasText: 'This device' })).toHaveText(/Chrome on Linux · added .* · This device/);
	await expect(rows.filter({ hasText: 'Safari on Mac' })).not.toContainText('This device');
	for (const width of [320, 390, 1280]) {
		await page.setViewportSize({ width, height: 844 });
		for (const row of await rows.all()) {
			const box = await row.boundingBox();
			const remove = await row.getByRole('button', { name: /^Remove/ }).boundingBox();
			const text = await row.getByText('· added').boundingBox();
			expect(Math.round((remove?.x ?? 0) + (remove?.width ?? 0)), `${width} px`).toBe(Math.round((box?.x ?? 0) + (box?.width ?? 0)));
			expect((text?.x ?? 0) + (text?.width ?? 0), `${width} px`).toBeLessThanOrEqual(remove?.x ?? 0);
		}
	}
});

test('at 360 px with 200 % text no word of a device breaks, and Remove stands under it', async ({ browser, context, page }) => {
	await fakePush(context);
	await freshMember(browser, page);
	await open(page);
	await turnOn(page).click();
	const device = region(page, 'Your devices').getByRole('listitem');
	await expect(device).toContainText('Chrome on Linux');
	expect.soft(await brokenWords(page, device, 360, 200)).toEqual([]);
	const [text, remove] = [await device.getByText('· added').boundingBox(), await device.getByRole('button', { name: /^Remove/ }).boundingBox()];
	expect(remove!.y).toBeGreaterThanOrEqual(text!.y + text!.height);
	expect(remove!.x).toBe(text!.x);
});

test.describe('an iPhone', () => {
	test.use({ userAgent: IPHONE_UA });
	test('that has not added glpbuddy to its Home Screen is told to', async ({ browser, context, page }) => {
		await fakePush(context);
		await freshMember(browser, page);
		await open(page);
		await expect(page.getByText(IOS, { exact: true })).toBeVisible();
		await expect(turnOn(page)).toHaveCount(0);
	});
});

test('notifications blocked by the browser say how to allow them, with no button', async ({ browser, context, page }) => {
	await fakePush(context, { permission: 'denied' });
	await freshMember(browser, page);
	await open(page);
	await expect(page.getByText(BLOCKED, { exact: true })).toBeVisible();
	await expect(turnOn(page)).toHaveCount(0);
});

test('a browser without Web Push says so', async ({ browser, context, page }) => {
	await context.addInitScript(() => {
		delete (window as { PushManager?: unknown }).PushManager;
	});
	await freshMember(browser, page);
	await open(page);
	await expect(region(page, 'This device').getByText(NO_BROWSER, { exact: true })).toBeVisible();
	await expect(turnOn(page)).toHaveCount(0);
});

test('a subscription made with an earlier server key is replaced', async ({ browser, context, page }) => {
	const earlier = Buffer.alloc(65, 7).toString('base64url');
	await fakePush(context, { seededKey: earlier });
	await freshMember(browser, page);
	await open(page);
	await turnOn(page).click();
	await expect(region(page, 'This device').getByText('On · Chrome on Linux')).toBeVisible();
	expect(await unsubscribed(page)).toBe(1);
	const held = await heldKey(page);
	expect(held).not.toBe(earlier);
	expect(Buffer.from(held ?? '', 'base64url')).toHaveLength(65);
});

test('ntfy on, a new topic, off', async ({ browser, context, page }) => {
	await context.grantPermissions(['clipboard-read', 'clipboard-write']);
	await fakePush(context);
	await freshMember(browser, page);
	await open(page);
	const ntfy = region(page, 'ntfy');
	await expect(ntfy.getByText('Off', { exact: true })).toBeVisible();
	await expect(ntfy.getByText(NTFY, { exact: true })).toBeVisible();
	await expect(ntfy.getByText(NEW_TOPIC, { exact: true })).toHaveCount(0);
	await ntfy.getByRole('button', { name: 'Turn on' }).click();
	const on = ntfy.getByText(/^On: server https:\/\/ntfy\.invalid · topic glpbuddy-[0-9A-Za-z]{22}$/);
	await expect(on).toBeVisible();
	await expect(page.getByText('ntfy on', { exact: true })).toBeVisible();
	await expect(ntfy.getByText(NTFY, { exact: true })).toBeVisible();
	await expect(ntfy.getByText(NEW_TOPIC, { exact: true })).toBeVisible();
	const topic = ((await on.textContent()) ?? '').split('topic ')[1];

	await ntfy.getByRole('button', { name: 'Copy' }).click();
	await expect(page.getByText('Topic copied')).toBeVisible();
	expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(topic);

	await ntfy.getByRole('button', { name: 'New topic' }).click();
	await expect(page.getByText('New topic made')).toBeVisible();
	await expect(on).toBeVisible();
	await expect(on).not.toHaveText(new RegExp(`topic ${topic}$`));
	await expect(ntfy.getByText(NEW_TOPIC, { exact: true })).toBeVisible();

	await ntfy.getByRole('button', { name: 'Turn off' }).click();
	await expect(ntfy.getByText('Off', { exact: true })).toBeVisible();
	await expect(page.getByText('ntfy off', { exact: true })).toBeVisible();
});

test('the schedule link goes to Medications', async ({ browser, page }) => {
	await freshMember(browser, page);
	await open(page);
	await expect(page.getByText(SCHEDULE, { exact: true })).toBeVisible();
	await page.getByRole('main').getByRole('link', { name: 'Medications' }).click();
	await expect(page).toHaveURL('/medications');
});

test.describe('without JavaScript', () => {
	test.use({ javaScriptEnabled: false });
	test('the page works as forms', async ({ browser, page }) => {
		await freshMember(browser, page);
		await page.goto('/notifications');
		await expect(region(page, 'This device').getByText(NO_BROWSER, { exact: true })).toBeVisible();
		const ntfy = region(page, 'ntfy');
		await ntfy.getByRole('button', { name: 'Turn on' }).click();
		const on = ntfy.getByText(/^On: server https:\/\/ntfy\.invalid · topic glpbuddy-[0-9A-Za-z]{22}$/);
		await expect(on).toBeVisible();
		await ntfy.getByRole('button', { name: 'New topic' }).click();
		// A reload asks for the page, and makes no further topic.
		await expect(page).toHaveURL('/notifications');
		const topic = await on.textContent();
		await page.reload();
		await expect(on).toHaveText(topic ?? '');
		await ntfy.getByRole('button', { name: 'Turn off' }).click();
		await expect(ntfy.getByText('Off', { exact: true })).toBeVisible();
	});
});
