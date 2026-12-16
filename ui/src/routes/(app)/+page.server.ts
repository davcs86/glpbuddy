import { toHttpError } from '@hom3lab/tenant-kit-server';
import { Code } from '@connectrpc/connect';
import { redirect } from '@sveltejs/kit';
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
import { doseView, formatDate, medications, namesOf, siteValue } from '../../lib/server/records.js';
import { lateRow, nextDoseViews, skippedView } from '../../lib/server/schedules.js';
import type { Actions, PageServerLoad } from './$types';

/** A latest entry: a dose, or a skipped scheduled dose. */
type Latest =
	| (ReturnType<typeof doseView> & { kind: 'dose' })
	| (ReturnType<typeof skippedView> & { kind: 'skipped' });

// Home: the one card for an account that manages people, the welcome form for a person with no profile yet, else
// the person's home: the rows of design spec 7.4 whose plans have shipped (the welcome form lives here so that
// signing in always lands on /).
export const load: PageServerLoad = async (event) => {
	const { user } = await event.parent();
	if (!hasRecord(user.roles)) return { mode: 'manager' as const };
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
		const home = await glp(event).getHome({});
		const used = home.suggestedLastUsed ? timestampDate(home.suggestedLastUsed).getTime() : undefined;
		return {
			mode: 'home' as const,
			profile,
			hasMedication: home.hasMedication,
			suggested:
				home.suggestedSite === Site.UNSPECIFIED
					? null
					: {
							label: siteLabel(siteValue(home.suggestedSite)),
							lastUsed: used === undefined ? '' : formatDate(used, zone)
						},
			nextDoses: nextDoseViews(home.nextDoses, names, zone, Date.now()),
			questions: home.lateQuestions.map((d) => lateRow(d, zone)),
			latest: home.latest.flatMap((e): Latest[] => {
				if (e.entry.case === 'dose') return [{ kind: 'dose', ...doseView(e.entry.value, names, zone) }];
				if (e.entry.case === 'skipped') return [{ kind: 'skipped', ...skippedView(e.entry.value, names, zone) }];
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
