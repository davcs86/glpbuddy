import { Code } from '@connectrpc/connect';
import { refusalOf, toHttpError } from '@hom3lab/tenant-kit-server';
import { MAX_DATE, MAX_PDF_RANGE_DAYS, MIN_DATE } from '../glp.js';
import { PDF_SECTIONS } from '../exports.js';
import { PDF_DEFAULT_DAYS } from './constants.js';

export type PdfValues = { from: string; to: string; sections: string[]; notes: boolean };

const DAY_MS = 86_400_000;

/** The ms of a calendar date at UTC midnight, or null when the text is not a real date. */
const dayMs = (v: string | null): number | null => {
	if (!v || !/^\d{4}-\d{2}-\d{2}$/.test(v)) return null;
	const ms = Date.parse(`${v}T00:00:00Z`);
	return Number.isNaN(ms) || new Date(ms).toISOString().slice(0, 10) !== v ? null : ms;
};

const within = (v: string) => v >= MIN_DATE && v <= MAX_DATE;

const dateOf = (ms: number) => new Date(ms).toISOString().slice(0, 10);

/** The PDF form as first shown: the last PDF_DEFAULT_DAYS ending today, every section, no notes. */
export const pdfDefaults = (today: string): PdfValues => ({
	from: dateOf((dayMs(today) ?? 0) - (PDF_DEFAULT_DAYS - 1) * DAY_MS),
	to: today,
	sections: PDF_SECTIONS.map((s) => s.value),
	notes: false
});

/** The form's values as sent, and the reason to refuse them, if any. */
export function readPdfQuery(q: URLSearchParams, _today: string): { values: PdfValues; reason: string | null } {
	const known = new Set<string>(PDF_SECTIONS.map((s) => s.value));
	const sent = new Set(q.getAll('sections'));
	const values: PdfValues = {
		from: q.get('from') ?? '',
		to: q.get('to') ?? '',
		sections: PDF_SECTIONS.map((s) => s.value).filter((v) => sent.has(v) && known.has(v)),
		notes: q.get('notes') === '1'
	};
	const from = dayMs(values.from);
	const to = dayMs(values.to);
	let reason: string | null = null;
	if (from === null || to === null || !within(values.from) || !within(values.to)) reason = 'dates';
	else if (to < from) reason = 'order';
	else if ((to - from) / DAY_MS + 1 > MAX_PDF_RANGE_DAYS) reason = 'too_long';
	else if (values.sections.length === 0) reason = 'no_sections';
	return { values, reason };
}

/** The /export URL a refused download goes back to, keeping the PDF form's values and the data format. */
export function backTo(values: PdfValues | null, format: string, key: 'pdf' | 'data', reason: string): string {
	const p = new URLSearchParams({ [key]: reason });
	if (values) {
		p.set('from', values.from);
		p.set('to', values.to);
		for (const s of values.sections) p.append('sections', s);
		if (values.notes) p.set('notes', '1');
	}
	if (format === 'csv') p.set('format', 'csv');
	return `/export?${p}`;
}

/** A file as an attachment, never cached; the name carries no one's name. */
export function attachment(bytes: Uint8Array, type: string, filename: string): Response {
	return new Response(bytes as BodyInit, {
		headers: {
			'content-type': type,
			'content-disposition': `attachment; filename="${filename}"`,
			'cache-control': 'no-store',
			'content-length': String(bytes.byteLength)
		}
	});
}

/** The reason a refused export goes back with; a lost session or a missing role is not one. */
export function reasonOf(err: unknown): string {
	const r = refusalOf(err);
	if (r?.code === Code.Unauthenticated || r?.code === Code.PermissionDenied) throw toHttpError(err);
	if (r?.code === Code.ResourceExhausted) return 'running';
	if (r?.code === Code.FailedPrecondition && r.name === 'export_too_large') return 'too_large';
	if (r?.code === Code.InvalidArgument && r.name === 'export_range') return 'too_long';
	return 'failed';
}
