import { toHttpError } from '@hom3lab/tenant-kit-server';
import { redirect } from '@sveltejs/kit';
import { LateState } from '../../../../lib/gen/glpbuddy/v1/glpbuddy_pb.js';
import {
	doseFormData,
	doseWriteFailed,
	matchesFor,
	readDoseForm,
	refusedDose
} from '../../../../lib/server/doses.js';
import { glp, noStore } from '../../../../lib/server/glp.js';
import { localFields, siteValue } from '../../../../lib/server/records.js';
import { formatNumber, NOT_SURE } from '../../../../lib/dose.js';
import { timestampDate } from '@bufbuild/protobuf/wkt';
import type { RequestEvent } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';

async function dose(event: RequestEvent<{ dose: string }>) {
	try {
		return (await glp(event).getDose({ id: event.params.dose })).dose;
	} catch (err) {
		throw toHttpError(err);
	}
}

// Edit dose: another person's dose, or none, is the kit's 404.
export const load: PageServerLoad = async (event) => {
	noStore(event);
	const d = await dose(event);
	const { zone, medications, sites } = await doseFormData(event, d?.medicationId);
	const ms = d?.takenAt ? timestampDate(d.takenAt).getTime() : 0;
	const at = localFields(ms, zone);
	return {
		id: event.params.dose,
		medications,
		sites,
		matches: await matchesFor(event, medications, ms, zone, event.params.dose),
		values: {
			medication: d?.medicationId ?? '',
			amount: d ? formatNumber(d.amountMinor, d.unit) : '',
			amountFor: d?.medicationId ?? '',
			date: at.date,
			time: at.time,
			// An injection logged without a site shows as "Not sure".
			site: d ? siteValue(d.site) || (medications.find((m) => m.id === d.medicationId)?.route === 'injection' ? NOT_SURE : '') : '',
			note: d?.note ?? '',
			unlinked: d?.unlinked ?? false
		}
	};
};

export const actions: Actions = {
	save: async (event) => {
		const d = await dose(event);
		const { zone, medications } = await doseFormData(event, d?.medicationId);
		const form = await readDoseForm(await event.request.formData(), medications, zone);
		if (!form.ok || !form.fields) return refusedDose(form.values, form.errors);
		let asks = false;
		try {
			const res = await glp(event).updateDose({ id: event.params.dose, dose: form.fields });
			asks = res.dose?.lateQuestion?.state === LateState.PENDING;
		} catch (err) {
			return doseWriteFailed(err, form.values);
		}
		redirect(303, asks ? `/doses/${event.params.dose}/question` : '/timeline');
	},
	delete: async (event) => {
		try {
			await glp(event).deleteDose({ id: event.params.dose });
		} catch (err) {
			throw toHttpError(err);
		}
		redirect(303, '/timeline');
	}
};
