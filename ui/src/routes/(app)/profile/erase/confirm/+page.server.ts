import { toHttpError } from '@hom3lab/tenant-kit-server';
import { timestampFromMs } from '@bufbuild/protobuf/wkt';
import { redirect } from '@sveltejs/kit';
import { server } from '../../../../../lib/server/api.js';
import { signOutEverywhere } from '../../../../../lib/server/erase.js';
import { codeOf, glp } from '../../../../../lib/server/glp.js';
import type { PageServerLoad } from './$types';

// The provider sends the person back here after the fresh sign-in the erase form asked for; the claims open once.
export const load: PageServerLoad = async (event) => {
	const claims = server().oidc?.claims(event, 'erase') ?? null;
	if (!claims) redirect(303, '/profile/erase?sso=retry');
	try {
		await glp(event).eraseMyRecord({
			ssoProof: { issuer: claims.iss, subject: claims.sub, authTime: timestampFromMs(claims.auth_time * 1000) }
		});
	} catch (err) {
		if (codeOf(err) !== undefined) redirect(303, '/profile/erase?sso=refused');
		throw toHttpError(err);
	}
	await signOutEverywhere(event);
	redirect(303, '/erased');
};
