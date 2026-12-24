import { SENTENCES } from '@hom3lab/tenant-kit-ui';
import { PdfSection } from './gen/glpbuddy/v1/glpbuddy_pb.js';

/** The PDF's sections as the page ticks them, in the PDF's order. */
export const PDF_SECTIONS: readonly {
	value: 'medications' | 'doses' | 'weight' | 'side_effects' | 'intake' | 'level';
	label: string;
	section: PdfSection;
}[] = [
	{ value: 'medications', label: 'Medications and schedules', section: PdfSection.MEDICATIONS },
	{ value: 'doses', label: 'Dose history', section: PdfSection.DOSES },
	{ value: 'weight', label: 'Weight', section: PdfSection.WEIGHT },
	{ value: 'side_effects', label: 'Side effects', section: PdfSection.SIDE_EFFECTS },
	{ value: 'intake', label: 'Intake', section: PdfSection.INTAKE },
	{ value: 'level', label: 'Estimated level', section: PdfSection.LEVEL }
];

const refusals = {
	dates: 'Enter a date',
	order: 'Choose an end on or after the start.',
	too_long: 'Choose a range of at most 366 days.',
	no_sections: 'Choose at least one section.',
	running: 'Another export is being made. Try again in a moment.',
	too_large: 'This PDF is too large. Choose a shorter range or fewer sections.',
	failed: SENTENCES.serverError
};

/** What the person reads for each reason the PDF form comes back with. */
export const PDF_REFUSALS: Record<string, string> = refusals;

/** The sentence for a reason in the URL; empty for any word that is not one of the table's own. */
export const refusalFor = (table: Record<string, string>, reason: string | null): string =>
	reason !== null && Object.hasOwn(table, reason) ? table[reason] : '';

/** The same for the data form; only a running, too large or failed export applies. */
export const DATA_REFUSALS: Record<string, string> = {
	running: refusals.running,
	too_large: 'Your record is too large to put in one file.',
	failed: refusals.failed
};
