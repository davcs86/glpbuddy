import { redirect } from '@sveltejs/kit';
import { PDF_SECTIONS } from '../../../../lib/exports.js';
import { EXPORT_TIMEOUT_MS } from '../../../../lib/server/constants.js';
import { attachment, backTo, readPdfQuery, reasonOf } from '../../../../lib/server/exports.js';
import { glp, profileOrRedirect } from '../../../../lib/server/glp.js';
import { localFields } from '../../../../lib/server/records.js';
import type { RequestHandler } from './$types';

// The clinician PDF as one attachment; a refused query or export goes back to the page with its reason.
export const GET: RequestHandler = async (event) => {
	const profile = await profileOrRedirect(event);
	const today = localFields(Date.now(), profile.timeZone).date;
	const { values, reason } = readPdfQuery(event.url.searchParams, today);
	if (reason) redirect(303, backTo(values, '', 'pdf', reason));
	try {
		const res = await glp(event).exportPdf(
			{
				fromDate: values.from,
				toDate: values.to,
				sections: PDF_SECTIONS.filter((s) => values.sections.includes(s.value)).map((s) => s.section),
				includeNotes: values.notes
			},
			{ timeoutMs: EXPORT_TIMEOUT_MS }
		);
		return attachment(res.pdf, 'application/pdf', `glpbuddy-${values.from}-${values.to}.pdf`);
	} catch (err) {
		redirect(303, backTo(values, '', 'pdf', reasonOf(err)));
	}
};
