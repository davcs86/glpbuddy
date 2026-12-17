import { PDF_REFUSALS } from './exports.js';

/** What the person reads for each reason the recap download comes back with; any other reason reads as failed. */
export const RECAP_REFUSALS: Record<string, string> = {
	running: PDF_REFUSALS.running,
	failed: "Couldn't make the PDF. Try again in a moment."
};
