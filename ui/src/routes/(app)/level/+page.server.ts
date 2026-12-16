import { toHttpError } from '@hom3lab/tenant-kit-server';
import { LevelRange } from '../../../lib/gen/glpbuddy/v1/glpbuddy_pb.js';
import { glp, profileOrRedirect } from '../../../lib/server/glp.js';
import { levelView } from '../../../lib/server/levels.js';
import { formatDate } from '../../../lib/server/records.js';
import type { PageServerLoad } from './$types';

const RANGES = [
	{ value: '2w', label: '2 weeks', range: LevelRange.TWO_WEEKS },
	{ value: '1m', label: '1 month', range: LevelRange.MONTH },
	{ value: '3m', label: '3 months', range: LevelRange.THREE_MONTHS },
	{ value: '6m', label: '6 months', range: LevelRange.SIX_MONTHS },
	{ value: 'all', label: 'All', range: LevelRange.ALL }
] as const;

// The estimated level page (the level page spec, without the side-effect overlay): the curves of a range, the
// numbers behind them as text and as a table, and how the estimate is worked out.
export const load: PageServerLoad = async (event) => {
	const profile = await profileOrRedirect(event);
	const zone = profile.timeZone;
	const range = RANGES.find((r) => r.value === event.url.searchParams.get('range')) ?? RANGES[1];
	try {
		const [series, meds] = await Promise.all([
			glp(event).getLevels({ range: range.range }),
			glp(event).listMedications({ includeArchived: true })
		]);
		const view = levelView(series.level, zone);
		const names = new Map(meds.medications.map((m) => [m.id, m.name]));
		return {
			range: range.value,
			ranges: RANGES.map((r) => ({ value: r.value, label: r.label, href: `?range=${r.value}` })),
			level: view,
			hasMedication: meds.medications.some((m) => !m.archived),
			withoutValues: (view?.withoutValues ?? []).map((id) => ({ id, name: names.get(id) ?? '' })),
			chartLabel: view
				? `Estimated level from ${formatDate(view.from, zone)} to ${formatDate(view.to, zone)}`
				: ''
		};
	} catch (err) {
		throw toHttpError(err);
	}
};
