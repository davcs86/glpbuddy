import { toHttpError } from '@hom3lab/tenant-kit-server';
import { fail } from '@sveltejs/kit';
import { glp, profileOf, profileOrRedirect, scripted } from '../../../lib/server/glp.js';
import { medications, siteOf, siteViews } from '../../../lib/server/records.js';
import type { Actions, PageServerLoad } from './$types';

// Injection sites (the sites page spec): a settings page, not a record form.
export const load: PageServerLoad = async (event) => {
	const { timeZone } = await profileOrRedirect(event);
	const meds = await medications(event, timeZone);
	try {
		const res = await glp(event).getSites({});
		const sites = siteViews(res, timeZone);
		// Oldest first: never used, in the fixed order (the sort is stable), then by last use.
		const last = res.sites.map((s) => (s.lastUsed ? Number(s.lastUsed.seconds) : -1));
		const oldest = sites
			.map((s, i) => ({ s, t: last[i] }))
			.sort((a, b) => a.t - b.t)
			.map((x) => x.s);
		return { hasInjection: meds.some((m) => m.route === 'injection'), sites, oldest };
	} catch (err) {
		throw toHttpError(err);
	}
};

export const actions: Actions = {
	default: async (event) => {
		await profileOf(event);
		const enabled = (await event.request.formData())
			.getAll('enabled')
			.filter((v): v is string => typeof v === 'string')
			.map(siteOf)
			.filter((s) => s !== 0);
		if (enabled.length === 0) return fail(400, { message: 'Keep at least one site' });
		try {
			await glp(event).putSiteSettings({ enabled: [...new Set(enabled)] });
		} catch (err) {
			throw toHttpError(err);
		}
		return { saved: !scripted(event) };
	}
};
