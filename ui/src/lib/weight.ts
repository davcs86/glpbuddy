// Weights and heights shown in the person's units. Every value arrives from the API in both columns (design spec
// 6.2); this file only picks the column and writes it, it never converts between units.

export type WeightUnitName = 'kg' | 'lb' | 'st_lb';
export type HeightUnitName = 'cm' | 'ft_in';

/** A weight both ways, as plain numbers: grams and hundredths of a pound. */
export type MassView = { grams: number; centiPounds: number };
/** A height both ways: millimetres and hundredths of an inch. */
export type LengthView = { millimetres: number; centiInches: number };

/** A form's one or two number fields: kg, lb or cm alone; st and lb, or ft and in. */
export type PairFields = { main: string; minor: string };

/** n / 10^places with at most places decimals, no trailing zeros: 8037, 2 → "80.37". */
function decimal(n: number, places: number): string {
	return (n / 10 ** places).toFixed(places).replace(/\.?0+$/, '');
}

/** The number to plot in unit: kilograms, else pounds (stones are drawn on a pound scale). */
export const plotValue = (m: MassView, unit: WeightUnitName) =>
	unit === 'kg' ? m.grams / 1000 : m.centiPounds / 100;

/**
 * A weight in unit: "80.37 kg", "176.4 lb", "12 st 8.37 lb". Exact is a stored value, to the hundredth; otherwise a
 * derived one (a trend, a change, a distance), to the tenth.
 */
export function formatMass(m: MassView, unit: WeightUnitName, exact = true): string {
	if (unit === 'kg') return `${decimal(exact ? Math.round(m.grams / 10) : Math.round(m.grams / 100), exact ? 2 : 1)} kg`;
	const centi = exact ? m.centiPounds : Math.round(m.centiPounds / 10) * 10;
	if (unit === 'lb') return `${decimal(centi, 2)} lb`;
	const st = Math.floor(centi / 1400);
	const lb = decimal(centi - st * 1400, 2);
	return st === 0 ? `${lb} lb` : `${st} st ${lb} lb`;
}

/** A signed change, to the tenth: "−1.2 kg", "+0.4 kg", "0 kg". */
export function formatChange(m: MassView, unit: WeightUnitName): string {
	const size = formatMass({ grams: Math.abs(m.grams), centiPounds: Math.abs(m.centiPounds) }, unit, false);
	const zero = unit === 'kg' ? Math.round(m.grams / 100) === 0 : Math.round(m.centiPounds / 10) === 0;
	if (zero) return size;
	return `${(unit === 'kg' ? m.grams : m.centiPounds) < 0 ? '−' : '+'}${size}`;
}

/** A band's edges in unit, exact: "78 kg to 82 kg". */
export const formatBand = (low: MassView, high: MassView, unit: WeightUnitName): string =>
	`${formatMass(low, unit)} to ${formatMass(high, unit)}`;

/** A tick on the weight axis, in pounds or kilograms as plotted: "80 kg", "176 lb", "12 st 8". */
export function formatTick(value: number, unit: WeightUnitName): string {
	const round = (v: number) => String(Math.round(v * 10) / 10);
	if (unit === 'kg') return `${round(value)} kg`;
	if (unit === 'lb') return `${round(value)} lb`;
	const st = Math.floor(value / 14);
	return `${st} st ${round(value - st * 14)}`;
}

/** A stored weight as a form shows it in unit. */
export function massFields(m: MassView | undefined, unit: WeightUnitName): PairFields {
	if (!m) return { main: '', minor: '' };
	if (unit === 'kg') return { main: decimal(Math.round(m.grams / 10), 2), minor: '' };
	if (unit === 'lb') return { main: decimal(m.centiPounds, 2), minor: '' };
	const st = Math.floor(m.centiPounds / 1400);
	return { main: String(st), minor: decimal(m.centiPounds - st * 1400, 2) };
}

/** A stored height as a form shows it in unit. */
export function lengthFields(l: LengthView | undefined, unit: HeightUnitName): PairFields {
	if (!l) return { main: '', minor: '' };
	if (unit === 'cm') return { main: decimal(l.millimetres, 1), minor: '' };
	const ft = Math.floor(l.centiInches / 1200);
	return { main: String(ft), minor: decimal(l.centiInches - ft * 1200, 2) };
}

/** A stored unit name as one of the weight units (kg when unknown). */
export const weightUnitName = (name: string): WeightUnitName => (name === 'lb' || name === 'st_lb' ? name : 'kg');
/** A stored unit name as one of the height units (cm when unknown). */
export const heightUnitName = (name: string): HeightUnitName => (name === 'ft_in' ? 'ft_in' : 'cm');

/** A stored value as typed (unit: kg, lb, cm, in, ml or floz; value: that unit's column) and the text a form drew for
 * it, re-sent unchanged while that text is not edited. */
export type Kept = { unit: string; value: string; main: string; minor: string };
