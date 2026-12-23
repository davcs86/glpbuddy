/** Minor units per display unit: micrograms for mg (mcg is whole), thousandths for units and ml (design spec 6.2). */
const SCALE: Record<string, bigint> = { mg: 1000n, mcg: 1n, units: 1000n, ml: 1000n };

/** The units a medication can be measured in, as the API names them. */
export const UNITS = ['mg', 'mcg', 'units', 'ml'] as const;

/** An amount in its display unit: 250n mg is "0.25 mg", 2500n is "2.5 mg". */
export function formatAmount(minor: bigint, unit: string): string {
	return `${formatNumber(minor, unit)} ${unit}`;
}

/** The number alone, as the amount field shows it: 250n mg is "0.25". */
export function formatNumber(minor: bigint, unit: string): string {
	const scale = SCALE[unit] ?? 1n;
	const whole = minor / scale;
	const frac = minor % scale;
	if (frac === 0n) return whole.toString();
	const digits = frac.toString().padStart(scale.toString().length - 1, '0').replace(/0+$/, '');
	return `${whole}.${digits}`;
}

/**
 * The minor units a person typed: up to three decimals for mg, units and ml, whole for mcg; a comma is a decimal
 * point. Null for anything else, and for zero.
 */
export function parseAmount(text: string, unit: string): bigint | null {
	const scale = SCALE[unit];
	if (scale === undefined) return null;
	const decimals = scale.toString().length - 1;
	const m = text.trim().replace(',', '.').match(/^(\d{1,9})(?:\.(\d+))?$/);
	if (!m || (m[2] !== undefined && m[2].length > decimals)) return null;
	const minor = BigInt(m[1]) * scale + BigInt((m[2] ?? '').padEnd(decimals, '0') || '0');
	return minor > 0n ? minor : null;
}

/** The eight injection sites in the fixed order of design spec 7.2, with their names. */
export const SITES = [
	{ value: 'abdomen_upper_left', label: 'Abdomen, upper left' },
	{ value: 'abdomen_upper_right', label: 'Abdomen, upper right' },
	{ value: 'abdomen_lower_left', label: 'Abdomen, lower left' },
	{ value: 'abdomen_lower_right', label: 'Abdomen, lower right' },
	{ value: 'thigh_left', label: 'Left thigh' },
	{ value: 'thigh_right', label: 'Right thigh' },
	{ value: 'arm_left_back', label: 'Back of left upper arm' },
	{ value: 'arm_right_back', label: 'Back of right upper arm' }
] as const;

export type SiteName = (typeof SITES)[number]['value'];

/** The site choice for an injection whose site the person does not know: it saves no site, and is never suggested. */
export const NOT_SURE = 'not_sure';

export const siteLabel = (site: string) => SITES.find((s) => s.value === site)?.label ?? '';

/** How a medication is taken, in the page specs' words. */
export const routeWord = (route: 'injection' | 'oral') => (route === 'injection' ? 'injection' : 'pill');

/** A site's state as the body map and the site list show it. */
export type SiteView = {
	site: SiteName;
	label: string;
	enabled: boolean;
	/** The last use's date, in the person's time zone; empty when never used. */
	lastUsed: string;
	timesUsed: number;
	next: boolean;
};

const parts = (s: SiteView) => [s.label, s.lastUsed ? `last used ${s.lastUsed}` : 'not used yet', ...(s.next ? ['Next'] : [])];

/** A site's full name and use: "Left thigh, last used 15 Dec 2026, Next" (the dose page spec's accessible names). */
export const siteName = (s: SiteView) => parts(s).join(', ');

/** The same as a line of text: "Left thigh · last used 15 Dec 2026 · Next". */
export const siteLine = (s: SiteView) => parts(s).join(' · ');
