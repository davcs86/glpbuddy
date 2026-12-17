import type { GetRecapResponse } from '../gen/glpbuddy/v1/glpbuddy_pb.js';
import { formatAmount } from '../dose.js';
import { effectLabel } from '../sideEffects.js';
import { formatChange, formatMass, type MassView, type WeightUnitName } from '../weight.js';
import { formatDate } from './records.js';
import { massView } from './weights.js';

const plural = (n: number, one: string) => (n === 1 ? `1 ${one}` : `${n} ${one}s`);

/** A local date ("2026-09-01") as the pages write it. */
const dateWords = (date: string) => formatDate(Date.parse(`${date}T12:00:00Z`), 'UTC');

const exact = (m: MassView | undefined, unit: WeightUnitName) => (m ? formatMass(m, unit) : '');

/**
 * The recap's facts in the PDF's order and words; only the names are whole here, where the PDF shortens a long one.
 */
export function recapView(r: GetRecapResponse, o: { unit: WeightUnitName; zone: string }) {
	const rows: { label: string; lines: string[] }[] = [];
	// Nothing else is set without a dose.
	if (!r.enough) return { enough: false, since: '', rows };
	const w = r.weight;
	const change = massView(w?.change);
	rows.push({
		label: 'Weight',
		lines: [
			w && change
				? `Started at ${exact(massView(w.starting), o.unit)} · now ${exact(massView(w.current), o.unit)} · lowest ${exact(massView(w.lowest), o.unit)} · change ${formatChange(change, o.unit)}`
				: 'No weight yet'
		]
	});
	const many = r.medications.length > 1;
	const meds = r.medications.map((m) => {
		const now = m.archived ? 'archived' : `now ${formatAmount(m.currentAmountMinor, m.unit)}`;
		return `${m.name}: first dose ${dateWords(m.firstDoseDate)} · ${plural(m.doses, 'dose')} · ${now}`;
	});
	if (r.moreMedications > 0) meds.push(`and ${r.moreMedications} more`);
	rows.push({ label: 'Medications', lines: meds });
	rows.push({
		label: 'Dose steps',
		lines: r.medications.map((m) => {
			const steps = (m.earlierSteps ? '… → ' : '') + m.stepsMinor.map((a) => formatAmount(a, m.unit)).join(' → ');
			return many ? `${m.name}: ${steps}` : steps;
		})
	});
	if (r.hasInjections) rows.push({ label: 'Sites', lines: [`${r.sitesUsed} of your ${r.sitesTotal} sites used`] });
	rows.push({
		label: 'Side effects',
		lines: [
			r.topEffects.length > 0
				? `Most logged: ${r.topEffects.map((c) => `${effectLabel(c.effect, c.name)} ${c.count}`).join(' · ')}`
				: 'None logged'
		]
	});
	const m = r.maintenance;
	if (m) {
		rows.push({
			label: 'Maintenance',
			lines: [plural(m.weeks, 'week') + (m.weighedDays > 0 ? ` · inside the band on ${m.insidePercent}% of days` : '')]
		});
	}
	return { enough: true, since: `Since ${dateWords(r.startDate)} · ${plural(r.weeks, 'week')}`, rows };
}
