import { toHttpError } from '@hom3lab/tenant-kit-server';
import { timestampFromMs } from '@bufbuild/protobuf/wkt';
import { effectLabel } from '../../../lib/sideEffects.js';
import { SIDE_EFFECT_RANGE_DAYS } from '../../../lib/server/constants.js';
import { glp, profileOrRedirect } from '../../../lib/server/glp.js';
import { localFields, medications, namesOf, zonedToMs } from '../../../lib/server/records.js';
import { sideEffectView } from '../../../lib/server/sideEffects.js';
import type { PageServerLoad } from './$types';

/** The ranges as the URL names them; level is the level page's range for the same days. */
const RANGES = [
	{ value: '30d', label: 'Last 30 days', level: '1m' },
	{ value: '3m', label: 'Last 3 months', level: '3m' },
	{ value: 'all', label: 'All', level: 'all' }
] as const;

const addDays = (date: string, days: number) => {
	const [y, m, d] = date.split('-').map(Number);
	return new Date(Date.UTC(y, m - 1, d + days)).toISOString().slice(0, 10);
};

// Side effects (the side effects page spec): a range of the person's entries, newest first, a page at a time, and
// how often each effect was logged in that range. The URL holds the range and the page token only.
export const load: PageServerLoad = async (event) => {
	const profile = await profileOrRedirect(event);
	const zone = profile.timeZone;
	const q = event.url.searchParams;
	const range = RANGES.find((r) => r.value === q.get('range')) ?? RANGES[0];
	const names = namesOf(await medications(event, zone));
	let from: number | null = null;
	if (range.value !== 'all') {
		const days = SIDE_EFFECT_RANGE_DAYS[range.value];
		from = zonedToMs(addDays(localFields(Date.now(), zone).date, 1 - days), '00:00', zone);
	}
	try {
		const [list, ever] = await Promise.all([
			glp(event).listSideEffects({
				from: from === null ? undefined : timestampFromMs(from),
				pageToken: q.get('page') ?? ''
			}),
			glp(event).listSideEffects({ pageSize: 1 })
		]);
		const older = new URLSearchParams({ range: range.value, page: list.nextPageToken });
		return {
			zone,
			range: range.value,
			ranges: RANGES.map((r) => ({ value: r.value, label: r.label, href: `?range=${r.value}` })),
			counts: list.counts.map((c) => `${effectLabel(c.effect, c.name)} ${c.count}`).join(' · '),
			entries: list.sideEffects.map((s) => sideEffectView(s, names, zone)),
			older: list.nextPageToken ? `?${older}` : '',
			levelHref: `/level?range=${range.level}&effects=1`,
			ever: ever.sideEffects.length > 0
		};
	} catch (err) {
		throw toHttpError(err);
	}
};
