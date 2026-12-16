// The estimated level as the page writes it (design spec 8.1, 8.4). The number is dose-equivalent, in the
// medication's own unit; it is never a concentration and is never graded.

/** Minor units per display unit, as `dose.ts` scales them: micrograms for mg, thousandths for units and ml. */
const SCALE: Record<string, number> = { mg: 1000, mcg: 1, units: 1000, ml: 1000 };

/** An estimate in its unit: "1.42 mg", "20 units"; two decimals, whole for mcg, with no trailing zeros. */
export function formatLevel(amountMinor: number, unit: string): string {
	const scale = SCALE[unit] ?? 1;
	const value = amountMinor / scale;
	if (scale === 1) return `${Math.round(value)} ${unit}`;
	return `${value.toFixed(2).replace(/\.?0+$/, '') || '0'} ${unit}`;
}

/** A value as a percentage of a curve's own peak in the range (design spec 8.3, several medications). */
export const percentOfPeak = (value: number, peak: number) => (peak > 0 ? (value / peak) * 100 : 0);
