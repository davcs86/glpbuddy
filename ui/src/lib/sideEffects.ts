import { BuiltinEffect, Severity, type EffectRef } from './gen/glpbuddy/v1/glpbuddy_pb.js';

/** The built-in effects in their fixed order: the form's value, the contract's value and the word shown. */
export const EFFECTS: readonly { id: string; builtin: BuiltinEffect; label: string }[] = [
	{ id: 'nausea', builtin: BuiltinEffect.NAUSEA, label: 'Nausea' },
	{ id: 'vomiting', builtin: BuiltinEffect.VOMITING, label: 'Vomiting' },
	{ id: 'diarrhoea', builtin: BuiltinEffect.DIARRHOEA, label: 'Diarrhoea' },
	{ id: 'constipation', builtin: BuiltinEffect.CONSTIPATION, label: 'Constipation' },
	{ id: 'heartburn_or_reflux', builtin: BuiltinEffect.HEARTBURN_OR_REFLUX, label: 'Heartburn or reflux' },
	{ id: 'stomach_pain', builtin: BuiltinEffect.STOMACH_PAIN, label: 'Stomach pain' },
	{ id: 'bloating', builtin: BuiltinEffect.BLOATING, label: 'Bloating' },
	{ id: 'burping', builtin: BuiltinEffect.BURPING, label: 'Burping' },
	{ id: 'reduced_appetite', builtin: BuiltinEffect.REDUCED_APPETITE, label: 'Reduced appetite' },
	{ id: 'fatigue', builtin: BuiltinEffect.FATIGUE, label: 'Fatigue' },
	{ id: 'headache', builtin: BuiltinEffect.HEADACHE, label: 'Headache' },
	{ id: 'dizziness', builtin: BuiltinEffect.DIZZINESS, label: 'Dizziness' },
	{ id: 'injection_site_reaction', builtin: BuiltinEffect.INJECTION_SITE_REACTION, label: 'Injection-site reaction' },
	{ id: 'hair_thinning', builtin: BuiltinEffect.HAIR_THINNING, label: 'Hair thinning' }
];

export const SEVERITIES = [
	{ value: 'mild', severity: Severity.MILD, label: 'Mild' },
	{ value: 'moderate', severity: Severity.MODERATE, label: 'Moderate' },
	{ value: 'severe', severity: Severity.SEVERE, label: 'Severe' }
] as const;

/** The word of an effect: a built-in's, or name for one of the person's own. */
export function effectLabel(effect: EffectRef | undefined, name: string): string {
	if (effect?.effect.case === 'builtin') {
		const b = effect.effect.value;
		return EFFECTS.find((e) => e.builtin === b)?.label ?? '';
	}
	return name;
}

const DAY_MS = 86_400_000;

/** How long after a dose, from the two dates ("2026-12-20") in the person's zone: "the same day as", "1 day after". */
export function daysAfter(dose: string, date: string): string {
	const n = (Date.parse(date) - Date.parse(dose)) / DAY_MS;
	if (n === 0) return 'the same day as';
	return `${n} ${n === 1 ? 'day' : 'days'} after`;
}

/** The sentence under the list of side effects (design spec 10, the side effects page spec). */
export const SIDE_EFFECTS_SENTENCE =
	'glpbuddy records what you felt and when. It cannot tell what caused it. If something worries you, contact your care team.';
