import { createECDH, randomBytes } from 'node:crypto';
import type { BrowserContext, Page } from '@playwright/test';

/** What a test sets on the fake browser: the permission it reports and a subscription made with another key. */
export type FakeOptions = { permission?: 'granted' | 'denied'; seededKey?: string };

/** A subscription the fake hands out: an endpoint on a public name and keys the API accepts. */
export function fakeSubscription() {
	const ecdh = createECDH('prime256v1');
	ecdh.generateKeys();
	return {
		endpoint: `https://push.example.com/send/${randomBytes(12).toString('hex')}`,
		p256dh: ecdh.getPublicKey().toString('base64url'),
		auth: randomBytes(16).toString('base64url')
	};
}

/**
 * Replaces PushManager.subscribe and getSubscription with a fake whose subscription lives in localStorage, counts
 * unsubscribe calls and records the applicationServerKey it was given; like Chrome, it refuses another key while a
 * subscription exists. Notification.permission is whatever localStorage "fake-push-permission" holds.
 */
export async function fakePush(context: BrowserContext, opts: FakeOptions = {}) {
	const sub = fakeSubscription();
	await context.addInitScript(
		({ sub, opts }) => {
			if (typeof PushManager === 'undefined') return;
			if (!localStorage.getItem('fake-push-seeded')) {
				localStorage.setItem('fake-push-seeded', '1');
				localStorage.setItem('fake-push-permission', opts.permission ?? 'granted');
				if (opts.seededKey) localStorage.setItem('fake-push', JSON.stringify({ key: opts.seededKey }));
			}
			Object.defineProperty(Notification, 'permission', {
				get: () => localStorage.getItem('fake-push-permission') ?? 'granted'
			});
			Notification.requestPermission = async () =>
				(localStorage.getItem('fake-push-permission') ?? 'granted') as NotificationPermission;
			const b64 = (buf: ArrayBuffer) =>
				btoa(String.fromCharCode(...new Uint8Array(buf)))
					.replace(/\+/g, '-')
					.replace(/\//g, '_')
					.replace(/=+$/, '');
			const read = () => JSON.parse(localStorage.getItem('fake-push') ?? 'null') as { key: string } | null;
			const make = () =>
				({
					endpoint: sub.endpoint,
					toJSON: () => ({ endpoint: sub.endpoint, keys: { p256dh: sub.p256dh, auth: sub.auth } }),
					unsubscribe: async () => {
						localStorage.removeItem('fake-push');
						localStorage.setItem(
							'fake-push-unsubscribed',
							String(Number(localStorage.getItem('fake-push-unsubscribed') ?? 0) + 1)
						);
						return true;
					}
				}) as unknown as PushSubscription;
			PushManager.prototype.subscribe = async function (options?: PushSubscriptionOptionsInit) {
				const key = b64(options?.applicationServerKey as ArrayBuffer);
				const held = read();
				if (held && held.key !== key) throw new DOMException('another key', 'InvalidStateError');
				localStorage.setItem('fake-push', JSON.stringify({ key }));
				localStorage.setItem('fake-push-given', key);
				return make();
			};
			PushManager.prototype.getSubscription = async function () {
				return read() ? make() : null;
			};
		},
		{ sub, opts }
	);
	return sub;
}

const stored = (page: Page, name: string) => page.evaluate((n) => localStorage.getItem(n), name);

/** How many times the page unsubscribed the fake. */
export const unsubscribed = async (page: Page) => Number((await stored(page, 'fake-push-unsubscribed')) ?? 0);
/** The base64url key the last subscribe was given, or null. */
export const givenKey = (page: Page) => stored(page, 'fake-push-given');
/** The base64url key the fake's subscription was made with, or null. */
export const heldKey = async (page: Page) =>
	(JSON.parse((await stored(page, 'fake-push')) ?? 'null') as { key: string } | null)?.key ?? null;
export const setPermission = (page: Page, permission: 'granted' | 'denied') =>
	page.evaluate((p) => localStorage.setItem('fake-push-permission', p), permission);
