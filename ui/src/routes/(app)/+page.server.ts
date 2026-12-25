import { toHttpError } from '@hom3lab/tenant-kit-server';
import { Code } from '@connectrpc/connect';
import { redirect } from '@sveltejs/kit';
import { dayLabel } from '@hom3lab/tenant-kit-ui';
import { hasRecord } from '../../lib/glp.js';
import {
	codeOf,
	glp,
	noStore,
	profileView,
	readProfileForm,
	refused,
	zones
} from '../../lib/server/glp.js';
import { timestampDate } from '@bufbuild/protobuf/wkt';
import { Site } from '../../lib/gen/glpbuddy/v1/glpbuddy_pb.js';
import { siteLabel } from '../../lib/dose.js';
import { PREFILL_DOSES } from '../../lib/server/constants.js';
import { lastDoses } from '../../lib/server/doses.js';
import { doseView, medications, msOf, namesOf, siteValue } from '../../lib/server/records.js';
import { lateRow, nextDoseViews, skippedView } from '../../lib/server/schedules.js';
import { levelView } from '../../lib/server/levels.js';
import { dayTotalsView, intakeView } from '../../lib/server/intakes.js';
import { INTAKE_KINDS, waterUnitName } from '../../lib/intake.js';
import { create } from '@bufbuild/protobuf';
import { DailyIntakeSchema } from '../../lib/gen/glpbuddy/v1/glpbuddy_pb.js';
import { sideEffectView } from '../../lib/server/sideEffects.js';
import { massView, standing, weightView } from '../../lib/server/weights.js';
import { formatChange, formatMass, weightUnitName } from '../../lib/weight.js';
import type { Actions, PageServerLoad } from './$types';

/** A latest entry: a dose, a skipped scheduled dose, a weight, a side effect or an intake. */
type Latest =
	| (ReturnType<typeof doseView> & { kind: 'dose' })
	| (ReturnType<typeof skippedView> & { kind: 'skipped' })
	| (ReturnType<typeof weightView> & { kind: 'weight' })
	| (ReturnType<typeof sideEffectView> & { kind: 'side_effect' })
	| (Omit<ReturnType<typeof intakeView>, 'kind'> & { kind: 'intake' });

// Home: the one card for an account that manages people or has no role, the welcome form for a person with no profile yet, else
// the person's home: the rows of design spec 7.4 whose plans have shipped (the welcome form lives here so that
// signing in always lands on /).
export const load: PageServerLoad = async (event) => {
	const { user, canReadUsers } = await event.parent();
	if (!hasRecord(user.roles)) return canReadUsers ? { mode: 'manager' as const } : { mode: 'no-role' as const };
	noStore(event);
	let profile;
	try {
		profile = profileView((await glp(event).getProfile({})).profile);
	} catch (err) {
		if (codeOf(err) === Code.NotFound) return { mode: 'welcome' as const, zones: zones() };
		throw toHttpError(err);
	}
	const zone = profile.timeZone;
	const names = namesOf(await medications(event, zone));
	try {
		const [home, recent] = await Promise.all([glp(event).getHome({}), glp(event).listDoses({ pageSize: PREFILL_DOSES })]);
		const unit = weightUnitName(profile.weightUnit);
		const w = home.weight;
		const waterUnit = waterUnitName(profile.waterUnit);
		const totals = dayTotalsView(home.intake?.today ?? create(DailyIntakeSchema), home.intake?.targets, waterUnit);
		const latestWeight = massView(w?.latest?.weight);
		const since = massView(w?.changeSinceStart);
		const month = massView(w?.changeLast30Days);
		const where = w?.band ? standing(w.band, unit) : null;
		const used = home.suggestedLastUsed ? timestampDate(home.suggestedLastUsed).getTime() : undefined;
		return {
			mode: 'home' as const,
			zone,
			profile,
			hasMedication: home.hasMedication,
			suggested:
				home.suggestedSite === Site.UNSPECIFIED
					? null
					: {
							label: siteLabel(siteValue(home.suggestedSite)),
							lastUsed: used === undefined ? '' : dayLabel(used, Date.now(), zone)
						},
			nextDoses: nextDoseViews(home.nextDoses, names, zone, Date.now()),
			lastDoses: lastDoses(recent.doses, zone),
			level: levelView(home.level, zone),
			questions: home.lateQuestions.map((d) => lateRow(d, names, zone)),
			weight:
				w?.latest && latestWeight
					? {
							latest: where
								? `${formatMass(latestWeight, unit)} · ${where.text.charAt(0).toLowerCase()}${where.text.slice(1)}`
								: `${formatMass(latestWeight, unit)} · ${dayLabel(msOf(w.latest.measuredAt) ?? 0, Date.now(), zone)}`,
							changes: where
								? ''
								: [
								since ? `${formatChange(since, unit)} since you started` : '',
								month ? `${formatChange(month, unit)} in the last 30 days` : ''
							]
								.filter(Boolean)
								.join(' · ')
						}
					: null,
			intake: INTAKE_KINDS.map((k) => ({
				kind: k.value,
				text: `${k.label} ${totals[k.value]}`,
				add: `Add ${k.value}`,
				href: `/intake/new?kind=${k.value}`
			})),
			latest: home.latest.flatMap((e): Latest[] => {
				if (e.entry.case === 'dose') return [{ kind: 'dose', ...doseView(e.entry.value, names, zone) }];
				if (e.entry.case === 'skipped') return [{ kind: 'skipped', ...skippedView(e.entry.value, names, zone) }];
				if (e.entry.case === 'weight') return [{ kind: 'weight', ...weightView(e.entry.value, unit, zone) }];
				if (e.entry.case === 'sideEffect')
					return [{ kind: 'side_effect', ...sideEffectView(e.entry.value, names, zone) }];
				if (e.entry.case === 'intake') return [{ ...intakeView(e.entry.value, waterUnit, zone), kind: 'intake' }];
				return [];
			})
		};
	} catch (err) {
		throw toHttpError(err);
	}
};

export const actions: Actions = {
	welcome: async (event) => {
		const form = readProfileForm(await event.request.formData());
		if (!form.ok) return refused(form.values, form.errors);
		try {
			await glp(event).createProfile({ settings: form.settings });
		} catch (err) {
			if (codeOf(err) === Code.InvalidArgument)
				return refused(form.values, { timeZone: 'Choose your time zone from the list' });
			if (codeOf(err) !== Code.AlreadyExists) throw toHttpError(err);
		}
		redirect(303, '/');
	}
};
