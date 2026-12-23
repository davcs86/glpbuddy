import { toHttpError } from '@hom3lab/tenant-kit-server';
import { timestampFromMs } from '@bufbuild/protobuf/wkt';
import { error, redirect } from '@sveltejs/kit';
import { INTAKE_KINDS, QUICK_ADDS, waterUnitName } from '../../../lib/intake.js';
import { INTAKE_LAST_DAYS } from '../../../lib/server/constants.js';
import { glp, profileOf, profileOrRedirect } from '../../../lib/server/glp.js';
import { addDays, daysTable, dayTotalsView, intakeView } from '../../../lib/server/intakes.js';
import { localFields, zonedToMs } from '../../../lib/server/records.js';
import type { Actions, PageServerLoad } from './$types';

// The Intake page (the intake page spec): today's totals against the targets, the last days, today's entries.
export const load: PageServerLoad = async (event) => {
	const profile = await profileOrRedirect(event);
	const zone = profile.timeZone;
	const unit = waterUnitName(profile.waterUnit);
	const today = localFields(Date.now(), zone).date;
	const from = zonedToMs(today, '00:00', zone);
	const to = zonedToMs(addDays(today, 1), '00:00', zone);
	try {
		const [daily, list] = await Promise.all([
			glp(event).getDailyIntake({ fromDate: addDays(today, 1 - INTAKE_LAST_DAYS), toDate: today }),
			glp(event).listIntakes({
				from: from === null ? undefined : timestampFromMs(from),
				to: to === null ? undefined : timestampFromMs(to),
				pageToken: event.url.searchParams.get('page') ?? ''
			})
		]);
		const now = daily.days[0] && dayTotalsView(daily.days[0], daily.targets, unit);
		return {
			zone,
			unit,
			quick: QUICK_ADDS[unit],
			today: INTAKE_KINDS.map((k) => ({
				kind: k.value,
				label: k.label,
				text: `${k.label} ${now?.[k.value] ?? ''}`,
				add: `Add ${k.value}`,
				href: `/intake/new?kind=${k.value}`
			})),
			days: daysTable(daily.days, daily.targets, unit, zone),
			entries: list.intakes.map((i) => intakeView(i, unit, zone)),
			older: list.nextPageToken ? `?page=${encodeURIComponent(list.nextPageToken)}` : ''
		};
	} catch (err) {
		throw toHttpError(err);
	}
};

export const actions: Actions = {
	// A quick add of water, now, in the unit its button was drawn in.
	quick: async (event) => {
		const profile = await profileOf(event);
		const form = await event.request.formData();
		const shown = form.get('water_shown');
		const unit = waterUnitName(typeof shown === 'string' ? shown : profile.waterUnit);
		const amount = Number(form.get('amount'));
		if (!QUICK_ADDS[unit].some((q) => q.value === amount)) error(400, 'Bad Request');
		try {
			await glp(event).logIntake({
				intake: {
					at: timestampFromMs(Date.now()),
					amount: {
						case: 'water',
						value: { value: { case: unit === 'ml' ? 'millilitres' : 'centiFluidOunces', value: BigInt(amount) } }
					},
					note: ''
				}
			});
		} catch (err) {
			throw toHttpError(err);
		}
		redirect(303, '/intake');
	}
};
