import { timestampFromMs } from '@bufbuild/protobuf/wkt';
import { fail, type RequestEvent } from '@sveltejs/kit';
import { toHttpError } from '@hom3lab/tenant-kit-server';
import { EntrySource, type BuiltinEffect, type EffectRef, type Severity, type SideEffect } from '../gen/glpbuddy/v1/glpbuddy_pb.js';
import { MAX_NOTE } from '../glp.js';
import { daysAfter, EFFECTS, effectLabel, SEVERITIES } from '../sideEffects.js';
import { FUTURE_TOLERANCE_MS } from './constants.js';
import { glp } from './glp.js';
import { formatDay, formatWhen, localFields, msOf, zonedToMs } from './records.js';

/** The person's own names, in the order the API lists them. */
export async function ownNames(event: RequestEvent): Promise<{ id: string; name: string }[]> {
	try {
		return (await glp(event).listSideEffectTypes({})).types.map((t) => ({ id: t.id, name: t.name }));
	} catch (err) {
		throw toHttpError(err);
	}
}

/** The word of a severity, lower case as the lists show it; empty for none. */
const severityWord = (s: Severity) => SEVERITIES.find((x) => x.severity === s)?.label.toLowerCase() ?? '';

/** A side effect as lists show it; text is "Nausea · mild · 2 days after a dose of Ozempic", each part when present. */
export function sideEffectView(s: SideEffect, names: Map<string, string>, zone: string) {
	const ms = msOf(s.occurredAt) ?? 0;
	const local = localFields(ms, zone);
	const effect = effectLabel(s.effect, s.name);
	const severity = severityWord(s.severity);
	const at = msOf(s.attributed?.takenAt);
	const medication = names.get(s.attributed?.medicationId ?? '') ?? '';
	const after =
		at === undefined ? '' : `${daysAfter(ms - at)} a dose${medication ? ` of ${medication}` : ''}`;
	return {
		id: s.id,
		day: local.date,
		dayLabel: formatDay(ms, zone),
		time: local.time,
		when: formatWhen(ms, zone),
		effect,
		severity,
		text: [effect, severity, after].filter(Boolean).join(' · '),
		mcp: s.source === EntrySource.MCP
	};
}

export type SideEffectValues = { effects: string[]; severity: string; date: string; time: string; note: string };

/** The form value of an effect: a built-in's id, or "type:<id>" for one of the person's own names. */
const effectValue = (e: EffectRef | undefined) =>
	e?.effect.case === 'builtin'
		? (EFFECTS.find((x) => x.builtin === e.effect.value)?.id ?? '')
		: e?.effect.case === 'typeId'
			? `type:${e.effect.value}`
			: '';

/** A new entry's fields: nothing ticked, none strong, now. */
export function newSideEffectValues(zone: string): SideEffectValues {
	const now = localFields(Date.now(), zone);
	return { effects: [], severity: '', date: now.date, time: now.time, note: '' };
}

/** A stored entry's fields. */
export function sideEffectValues(s: SideEffect | undefined, zone: string): SideEffectValues {
	const at = localFields(msOf(s?.occurredAt) ?? 0, zone);
	return {
		effects: s?.effect ? [effectValue(s.effect)] : [],
		severity: SEVERITIES.find((x) => x.severity === s?.severity)?.value ?? '',
		date: at.date,
		time: at.time,
		note: s?.note ?? ''
	};
}

const text = (form: FormData, name: string) => {
	const v = form.get(name);
	return typeof v === 'string' ? v.trim() : '';
};

/**
 * Reads and checks the side-effect form: log takes any number of effects, edit exactly one; own is the person's own
 * ids, the only ones "type:<id>" may name. A refusal carries every value.
 */
export function readSideEffectForm(form: FormData, zone: string, mode: 'log' | 'edit', own: string[] = []) {
	const posted = [...new Set(form.getAll('effect').filter((v): v is string => typeof v === 'string'))];
	const builtin: BuiltinEffect[] = [];
	const typeIds: string[] = [];
	const effects: string[] = [];
	for (const v of posted) {
		const b = EFFECTS.find((e) => e.id === v);
		if (b) builtin.push(b.builtin);
		else if (v.startsWith('type:') && own.includes(v.slice(5))) typeIds.push(v.slice(5));
		else continue;
		effects.push(v);
	}
	const severity = SEVERITIES.find((x) => x.value === text(form, 'severity'));
	const raw = form.get('note');
	const values: SideEffectValues = {
		effects,
		severity: severity?.value ?? '',
		date: text(form, 'date'),
		time: text(form, 'time'),
		note: typeof raw === 'string' ? raw : ''
	};
	const errors: Record<string, string> = {};
	if (effects.length === 0 || (mode === 'edit' && effects.length !== 1)) errors.effect = 'Choose what you felt';
	const at = zonedToMs(values.date, values.time, zone);
	if (at === null) errors.when = 'Enter a date and a time';
	else if (at > Date.now() + FUTURE_TOLERANCE_MS) errors.when = "The time can’t be in the future.";
	else if (at < Date.UTC(2000, 0, 1)) errors.when = "The date can’t be before 2000.";
	if ([...values.note].length > MAX_NOTE) errors.note = `At most ${MAX_NOTE} characters`;
	const ok = Object.keys(errors).length === 0;
	const common = { occurredAt: timestampFromMs(at ?? 0), severity: severity?.severity ?? 0, note: values.note };
	return {
		values,
		errors,
		ok,
		log: ok ? { builtin, typeIds, ...common } : undefined,
		edit:
			ok && effects.length === 1
				? {
						effect: { effect: builtin.length ? { case: 'builtin' as const, value: builtin[0] } : { case: 'typeId' as const, value: typeIds[0] } },
						...common
					}
				: undefined
	};
}

/** A refused side-effect form: 400 with every value, and the key of one that adds. */
export const refusedSideEffect = (values: SideEffectValues, errors: Record<string, string>, key?: string) =>
	fail(400, { values, errors, key });
