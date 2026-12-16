import { toHttpError } from '@hom3lab/tenant-kit-server';
import { Code, ConnectError } from '@connectrpc/connect';
import { fail, type RequestEvent } from '@sveltejs/kit';
import { NOT_ON, TOO_MANY } from '../../../lib/notifications.js';
import { PUSH_DEVICE_COOKIE, PUSH_DEVICE_COOKIE_DAYS } from '../../../lib/server/constants.js';
import { codeOf, glp, profileOrRedirect } from '../../../lib/server/glp.js';
import { deviceLabel, settingsView } from '../../../lib/server/notifications.js';
import type { Actions, PageServerLoad } from './$types';

// The Notifications page (its page spec): this device, the person's devices and ntfy, each a form that posts.
export const load: PageServerLoad = async (event) => {
	const { timeZone } = await profileOrRedirect(event);
	try {
		const res = await glp(event).getNotificationSettings({});
		return settingsView(res, event.cookies.get(PUSH_DEVICE_COOKIE), timeZone);
	} catch (err) {
		throw toHttpError(err);
	}
};

const cookiePath = '/notifications';

/** A device that is already gone counts as removed. */
async function removeDevice(event: RequestEvent, id: string) {
	try {
		await glp(event).removePushDevice({ id });
	} catch (err) {
		if (codeOf(err) !== Code.NotFound) throw toHttpError(err);
	}
}

/** The API's refusal as its name, or '' for anything else. */
const refusal = (err: unknown) => (err instanceof ConnectError ? err.rawMessage : '');

export const actions: Actions = {
	on: async (event) => {
		const form = await event.request.formData();
		const text = (name: string) => String(form.get(name) ?? '');
		try {
			const res = await glp(event).registerPushDevice({
				endpoint: text('endpoint'),
				p256dh: text('p256dh'),
				auth: text('auth'),
				label: deviceLabel(event.request.headers.get('user-agent') ?? '')
			});
			if (res.device)
				event.cookies.set(PUSH_DEVICE_COOKIE, res.device.id, {
					path: cookiePath,
					httpOnly: true,
					sameSite: 'lax',
					secure: event.url.protocol === 'https:',
					maxAge: PUSH_DEVICE_COOKIE_DAYS * 86400
				});
		} catch (err) {
			if (codeOf(err) === Code.FailedPrecondition || codeOf(err) === Code.InvalidArgument)
				return fail(400, { message: refusal(err) === 'too_many_devices' ? TOO_MANY : NOT_ON });
			throw toHttpError(err);
		}
		return { toast: 'Reminders on for this device' };
	},
	off: async (event) => {
		const id = event.cookies.get(PUSH_DEVICE_COOKIE);
		if (id) await removeDevice(event, id);
		event.cookies.delete(PUSH_DEVICE_COOKIE, { path: cookiePath });
		return { toast: 'Reminders off for this device' };
	},
	remove: async (event) => {
		const id = String((await event.request.formData()).get('id') ?? '');
		await removeDevice(event, id);
		if (event.cookies.get(PUSH_DEVICE_COOKIE) === id) event.cookies.delete(PUSH_DEVICE_COOKIE, { path: cookiePath });
		return { toast: 'Device removed' };
	},
	ntfy_on: async (event) => {
		try {
			await glp(event).enableNtfy({});
		} catch (err) {
			throw toHttpError(err);
		}
		return { toast: 'ntfy on' };
	},
	ntfy_new: async (event) => {
		try {
			await glp(event).regenerateNtfyTopic({});
		} catch (err) {
			throw toHttpError(err);
		}
		return { toast: 'New topic made' };
	},
	ntfy_off: async (event) => {
		try {
			await glp(event).disableNtfy({});
		} catch (err) {
			throw toHttpError(err);
		}
		return { toast: 'ntfy off' };
	}
};
