import { redirect } from '@sveltejs/kit';
import { EXPORT_TIMEOUT_MS } from '../../../../lib/server/constants.js';
import { attachment, reasonOf } from '../../../../lib/server/exports.js';
import { glp, profileOrRedirect } from '../../../../lib/server/glp.js';
import { localFields } from '../../../../lib/server/records.js';
import type { RequestHandler } from './$types';

// The recap PDF as one attachment; a refused export goes back to the page with its reason, any but running as failed.
export const GET: RequestHandler = async (event) => {
	const profile = await profileOrRedirect(event);
	try {
		const res = await glp(event).exportRecapPdf({}, { timeoutMs: EXPORT_TIMEOUT_MS });
		const today = localFields(Date.now(), profile.timeZone).date;
		return attachment(res.pdf, 'application/pdf', `glpbuddy-recap-${today}.pdf`);
	} catch (err) {
		redirect(303, `/recap?pdf=${reasonOf(err) === 'running' ? 'running' : 'failed'}`);
	}
};
