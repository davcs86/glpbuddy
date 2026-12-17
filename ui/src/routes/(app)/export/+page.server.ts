import { DATA_REFUSALS, PDF_REFUSALS, refusalFor } from '../../../lib/exports.js';
import { pdfDefaults, readPdfQuery } from '../../../lib/server/exports.js';
import { profileOrRedirect } from '../../../lib/server/glp.js';
import { localFields } from '../../../lib/server/records.js';
import type { PageServerLoad } from './$types';

// Export (the export page spec): the PDF form and the data form; a refused download comes back here with its reason and
// the form's values in the URL.
export const load: PageServerLoad = async (event) => {
	const profile = await profileOrRedirect(event);
	const today = localFields(Date.now(), profile.timeZone).date;
	const q = event.url.searchParams;
	const pdf = refusalFor(PDF_REFUSALS, q.get('pdf'));
	const data = refusalFor(DATA_REFUSALS, q.get('data'));
	const kept = (pdf || data) && q.has('from');
	return {
		values: kept ? readPdfQuery(q, today).values : pdfDefaults(today),
		format: q.get('format') === 'csv' ? 'csv' : 'json',
		pdfRefusal: pdf,
		dataRefusal: data
	};
};
