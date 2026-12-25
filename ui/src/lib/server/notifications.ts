import type { GetNotificationSettingsResponse } from '../gen/glpbuddy/v1/glpbuddy_pb.js';
import { dayLabel } from '@hom3lab/tenant-kit-ui';
import { msOf } from './records.js';

// The closed set of words of the kit's device-label.ts, which @hom3lab/tenant-kit-server does not export.
const BROWSERS: [RegExp, string][] = [
	[/Edg(e|A|iOS)?\//, 'Edge'],
	[/OPR\/|Opera/, 'Opera'],
	[/Firefox\/|FxiOS\//, 'Firefox'],
	[/Chrome\/|CriOS\//, 'Chrome'],
	[/Version\/.*Safari\//, 'Safari']
];
const SYSTEMS: [RegExp, string][] = [
	[/iPhone/, 'iPhone'],
	[/iPad/, 'iPad'],
	[/Android/, 'Android'],
	[/CrOS/, 'ChromeOS'],
	[/Macintosh|Mac OS X/, 'Mac'],
	[/Windows/, 'Windows'],
	[/Linux|X11/, 'Linux']
];

/** A coarse name for a device, from a closed set of words: never the user agent's own text. */
export function deviceLabel(userAgent: string): string {
	const ua = userAgent.slice(0, 512);
	const browser = BROWSERS.find(([re]) => re.test(ua))?.[1] ?? 'Browser';
	const system = SYSTEMS.find(([re]) => re.test(ua))?.[1];
	return system ? `${browser} on ${system}` : browser;
}

export type DeviceView = { id: string; label: string; added: string; text: string };

/** What the page shows of the person's notification settings; thisDevice is the cookie's id when it is one of theirs. */
export function settingsView(res: GetNotificationSettingsResponse, thisDevice: string | undefined, zone: string) {
	const devices: DeviceView[] = res.devices.map((d) => {
		const added = dayLabel(msOf(d.addedAt) ?? 0, Date.now(), zone);
		return { id: d.id, label: d.label, added, text: `${d.label} · added ${added}` };
	});
	const mine = devices.find((d) => d.id === thisDevice);
	return {
		push: res.pushAvailable,
		publicKey: res.vapidPublicKey,
		devices,
		thisDevice: mine ? { id: mine.id, label: mine.label } : null,
		ntfy: res.ntfyAvailable,
		server: res.ntfyServer,
		topic: res.ntfyTopic
	};
}
