// What the weight chart and the level chart share: the axis steps. Everything else each chart draws itself
// (COMPONENTS §12: a chart is not a kit component).

/** The axis for a range of values: a rounded low and high and the ticks between them, four or so. */
export function ticksFor(lo: number, hi: number): { low: number; high: number; ticks: number[] } {
	if (hi - lo < 1) [lo, hi] = [lo - 0.5, hi + 0.5];
	const raw = (hi - lo) / 3;
	const step = [0.02, 0.05, 0.1, 0.2, 0.5, 1, 2, 5, 10, 20, 50, 100].find((s) => s >= raw) ?? 200;
	const low = Math.floor(lo / step) * step;
	const high = Math.ceil(hi / step) * step;
	const ticks: number[] = [];
	for (let v = low; v <= high + step / 2; v += step) ticks.push(Math.round(v * 100) / 100);
	return { low, high, ticks };
}
