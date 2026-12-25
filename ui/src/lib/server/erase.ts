import type { RequestEvent } from '@sveltejs/kit';
import { auth } from '@hom3lab/tenant-kit-server';
import { server } from './api.js';

/** Signs the person out everywhere after their record was erased, and answers the page that says so. A sign-out that
 * fails must not hide that the record is gone: this browser is signed out in any case, the page names the others. */
export async function signOutEverywhere(event: RequestEvent): Promise<string> {
	const { api } = server();
	let page = '/erased';
	try {
		const session = api.forRequest(event).session;
		const { sessions } = await session.listSessions({});
		for (const s of sessions) if (!s.current) await session.revokeSession({ sessionId: s.id });
	} catch {
		page = '/erased?devices=1';
	}
	await auth.signOut(event, api);
	return page;
}
