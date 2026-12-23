import { InsightsRange, type EffectCount, type GetInsightsResponse } from '../gen/glpbuddy/v1/glpbuddy_pb.js';
import { formatAmount, SITES } from '../dose.js';
import { againstTarget, unitWord, waterNumber, type WaterUnitName } from '../intake.js';
import { effectLabel } from '../sideEffects.js';
import { formatChange, formatMass, type WeightUnitName } from '../weight.js';
import { volumeView } from './intakes.js';
import { massView } from './weights.js';

/** The ranges as the URL names them: 3m is the default. */
export const INSIGHTS_RANGES = [
	{ value: '3m', label: '3 months', range: InsightsRange.THREE_MONTHS },
	{ value: '6m', label: '6 months', range: InsightsRange.SIX_MONTHS },
	{ value: 'start', label: 'Since the start', range: InsightsRange.SINCE_START },
	{ value: 'custom', label: 'Custom', range: InsightsRange.CUSTOM }
] as const;

export const INSIGHTS_SENTENCE =
	'These are counts and differences from what you logged. They do not show that one dose or site works better than another.';

const onDate = (date: string, opts: Intl.DateTimeFormatOptions) =>
	new Intl.DateTimeFormat('en-GB', { timeZone: 'UTC', ...opts }).format(Date.parse(`${date}T12:00:00Z`));
const short = (date: string) => onDate(date, { day: 'numeric', month: 'short' });
/** A count with its word: "1 dose", "8 doses". */
const some = (n: number | string, one: string) => `${n} ${String(n) === '1' ? one : `${one}s`}`;
const full = (date: string) => onDate(date, { day: 'numeric', month: 'short', year: 'numeric' });

/** "2026-09" as "September 2026". */
const monthLabel = (month: string) => onDate(`${month}-01`, { month: 'long', year: 'numeric' });

/** Days as weeks to one decimal, no trailing ".0": 28 → "4", 36 → "5.1". */
const weeksOf = (days: number) => (days / 7).toFixed(1).replace(/\.0$/, '');

const counts = (list: EffectCount[]) => list.map((c) => `${effectLabel(c.effect, c.name)} ${c.count}`).join(' · ');

const targetOf = (n: bigint | undefined) => (n !== undefined && n > 0n ? String(n) : null);

/** The page's tables and lists as text, from one GetInsights answer. */
export function insightsView(
	res: GetInsightsResponse,
	o: { weightUnit: WeightUnitName; water: WaterUnitName; today: string }
) {
	const longest = Math.max(1, ...res.byDose.map((p) => p.days));
	const byDose = res.byDose.map((p) => {
		const start = massView(p.weightStart);
		const end = massView(p.weightEnd);
		const change = massView(p.change);
		const perWeek = massView(p.changePerWeek);
		return {
			key: `${p.amountMinor}:${p.fromDate}`,
			amount: formatAmount(p.amountMinor, res.unit),
			dates: `${short(p.fromDate)} – ${p.toDate === o.today ? '…' : short(p.toDate)}`,
			doses: p.doses,
			weeks: weeksOf(p.days),
			count: `${some(p.doses, 'dose')} in ${some(weeksOf(p.days), 'week')}`,
			weights: start && end ? `${formatMass(start, o.weightUnit, false)} → ${formatMass(end, o.weightUnit, false)}` : null,
			change: change ? formatChange(change, o.weightUnit) : null,
			perWeek: perWeek ? formatChange(perWeek, o.weightUnit) : null,
			bar: p.days / longest
		};
	});
	const showWeights = res.byDose.some((p) => p.weightStart || p.weightEnd);
	const most = Math.max(1, ...res.bySite.map((s) => s.injections));
	const sites = res.hasInjections
		? res.bySite.map((s) => ({
				key: s.site,
				label: SITES[s.site - 1]?.label ?? '',
				injections: s.injections,
				last: full(s.lastDate),
				count: `${some(s.injections, 'injection')} · last ${s.lastDate.slice(0, 4) === o.today.slice(0, 4) ? short(s.lastDate) : full(s.lastDate)}`,
				effects: counts(s.sideEffects) || 'none logged',
				bar: s.injections / most
			}))
		: null;
	const months = res.sideEffectsByMonth.map((m) => ({ key: m.month, label: monthLabel(m.month), text: counts(m.counts) }));
	const t = res.targets;
	const weeks = res.intakeByWeek.map((w) => {
		const parts: string[] = [];
		if (w.proteinGrams > 0n) parts.push(`protein ${againstTarget(String(w.proteinGrams), targetOf(t?.proteinGrams), 'g')}`);
		if (w.caloriesKcal > 0n) parts.push(`calories ${againstTarget(String(w.caloriesKcal), targetOf(t?.caloriesKcal), 'kcal')}`);
		const water = volumeView(w.water);
		if (water && (water.millilitres > 0 || water.centiFluidOunces > 0)) {
			const goal = volumeView(t?.water);
			const target = goal && goal.millilitres > 0 ? waterNumber(goal, o.water) : null;
			parts.push(`water ${againstTarget(waterNumber(water, o.water), target, unitWord('water', o.water))}`);
		}
		return { key: w.weekStart, label: `Week of ${short(w.weekStart)}`, text: parts.join(' · ') };
	});
	return { byDose, showWeights, sites, months, weeks };
}

/** What the person reads for each refusal of GetInsights; undefined for any other. */
export const insightsRefusal = (name: string): string | undefined =>
	({
		insights_range: 'Choose a start on or before the end, at most 10 years apart.',
		insights_too_large: 'This range holds too many entries to summarise. Choose a shorter range.'
	})[name];
