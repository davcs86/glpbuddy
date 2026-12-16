import { MAX_PUSH_DEVICES } from './constants.js';

/** The Notifications page's sentences that its page spec does not give. */
export const BLOCKED = "Notifications are blocked for this site. Allow them in your browser's site settings, then reload this page.";
export const NO_BROWSER = "This browser can't show reminders. Due doses still show on Home.";
export const NO_DEVICE = 'No device has reminders on.';
export const TOO_MANY = `You can turn reminders on for up to ${MAX_PUSH_DEVICES} devices. Remove one first.`;
export const NOT_ON = "Couldn't turn on reminders on this device.";
export const IOS = 'Add glpbuddy to your Home Screen first, then open it from there and turn reminders on.';

/** The bytes of a base64url string, as pushManager.subscribe takes the server's key. */
export function keyBytes(base64url: string): Uint8Array<ArrayBuffer> {
	const b64 = base64url.replace(/-/g, '+').replace(/_/g, '/');
	const raw = atob(b64 + '='.repeat((4 - (b64.length % 4)) % 4));
	return Uint8Array.from(raw, (c) => c.charCodeAt(0));
}

/** What this browser can do for reminders; the iPhone or iPad case comes first, as there Web Push exists only once installed. */
export function deviceState(): 'unsupported' | 'ios' | 'denied' | 'ready' {
	const apple = /iPhone|iPad/.test(navigator.userAgent) || (/Macintosh/.test(navigator.userAgent) && navigator.maxTouchPoints > 1);
	const standalone = matchMedia('(display-mode: standalone)').matches || (navigator as { standalone?: boolean }).standalone === true;
	if (apple && !standalone) return 'ios';
	if (!('serviceWorker' in navigator) || !('PushManager' in window)) return 'unsupported';
	if (Notification.permission === 'denied') return 'denied';
	return 'ready';
}
