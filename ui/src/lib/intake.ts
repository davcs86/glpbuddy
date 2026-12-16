// Intake in the person's units. A water volume arrives from the API in both columns (design spec 6.2); this file only
// picks the column and writes it, it never converts between units.

export type IntakeKind = 'protein' | 'calories' | 'water';
export type WaterUnitName = 'ml' | 'floz';

export const INTAKE_KINDS: readonly { value: IntakeKind; label: 'Protein' | 'Calories' | 'Water' }[] = [
	{ value: 'protein', label: 'Protein' },
	{ value: 'calories', label: 'Calories' },
	{ value: 'water', label: 'Water' }
];

/** A volume both ways, as plain numbers: millilitres and hundredths of a US fluid ounce. */
export type VolumeView = { millilitres: number; centiFluidOunces: number };

/** The sentence at the top of the add and edit form (the intake page spec). */
export const INTAKE_SENTENCE = 'Type the numbers from wherever you track food. glpbuddy has no food list.';

/** A quick add's button and its amount: millilitres, or hundredths of a US fluid ounce. */
export const QUICK_ADDS: Record<WaterUnitName, readonly { label: string; value: number }[]> = {
	ml: [
		{ label: '+250 ml', value: 250 },
		{ label: '+500 ml', value: 500 }
	],
	floz: [
		{ label: '+8 fl oz', value: 800 },
		{ label: '+16 fl oz', value: 1600 }
	]
};

/** Hundredths as a number with no trailing zeros: 845 → "8.45", 800 → "8". */
export const centiText = (n: number) => (n / 100).toFixed(2).replace(/\.?0+$/, '');

/** A volume's number in unit: "250", "8.45". */
export const waterNumber = (v: VolumeView, unit: WaterUnitName) =>
	unit === 'ml' ? String(v.millilitres) : centiText(v.centiFluidOunces);

/** A volume in unit: "250 ml", "8.45 fl oz". */
export const formatWater = (v: VolumeView, unit: WaterUnitName) => `${waterNumber(v, unit)} ${unitWord('water', unit)}`;

/** The unit written after an amount of kind. */
export const unitWord = (kind: IntakeKind, water: WaterUnitName): 'g' | 'kcal' | 'ml' | 'fl oz' =>
	kind === 'protein' ? 'g' : kind === 'calories' ? 'kcal' : water === 'ml' ? 'ml' : 'fl oz';

/** A total against its target and nothing more: "30 of 120 g", or "30 g" without a target. */
export const againstTarget = (n: string, target: string | null, unit: string) =>
	target === null ? `${n} ${unit}` : `${n} of ${target} ${unit}`;

/** A stored unit name as one of the water units (ml when unknown). */
export const waterUnitName = (name: string): WaterUnitName => (name === 'floz' ? 'floz' : 'ml');
