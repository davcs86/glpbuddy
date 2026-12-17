import { redirect } from '@sveltejs/kit';
import { RecordFormat } from '../../../../lib/gen/glpbuddy/v1/glpbuddy_pb.js';
import { EXPORT_TIMEOUT_MS } from '../../../../lib/server/constants.js';
import { attachment, backTo, reasonOf } from '../../../../lib/server/exports.js';
import { glp, profileOrRedirect } from '../../../../lib/server/glp.js';
import { localFields } from '../../../../lib/server/records.js';
import type { RequestHandler } from './$types';

const FORMATS = {
	json: { format: RecordFormat.JSON, type: 'application/json', ext: 'json' },
	csv: { format: RecordFormat.CSV_ZIP, type: 'application/zip', ext: 'zip' }
} as const;

// The whole record as one JSON file or a ZIP of CSV files, as an attachment.
export const GET: RequestHandler = async (event) => {
	const profile = await profileOrRedirect(event);
	const asked = event.url.searchParams.get('format') ?? '';
	if (asked !== 'json' && asked !== 'csv') redirect(303, backTo(null, '', 'data', 'failed'));
	const kind = FORMATS[asked];
	try {
		const res = await glp(event).exportRecord({ format: kind.format }, { timeoutMs: EXPORT_TIMEOUT_MS });
		const today = localFields(Date.now(), profile.timeZone).date;
		return attachment(res.content, kind.type, `glpbuddy-record-${today}.${kind.ext}`);
	} catch (err) {
		redirect(303, backTo(null, asked, 'data', reasonOf(err)));
	}
};
