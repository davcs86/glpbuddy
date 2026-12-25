/** The fixed sentence on who could read the database (design spec 18, residual 4; 19, item 6). */
export const OPERATOR_SENTENCE =
	'The person who operates the server glpbuddy runs on could read its database and its backups.';

/** Whether roles open a record of one's own. */
export const hasRecord = (roles: readonly string[]) => roles.includes('member');

export const WEIGHT_UNITS = [
	{ value: 'kg', label: 'kg' },
	{ value: 'lb', label: 'lb' },
	{ value: 'st_lb', label: 'st and lb' }
] as const;
export const HEIGHT_UNITS = [
	{ value: 'cm', label: 'cm' },
	{ value: 'ft_in', label: 'ft and in' }
] as const;
export const WATER_UNITS = [
	{ value: 'ml', label: 'ml' },
	{ value: 'floz', label: 'US fl oz' }
] as const;

/** The longest display name the API accepts. */
export const MAX_DISPLAY_NAME = 60;

/** The longest note and medication name, and the custom hours' range, that the API accepts (its contract's rules). */
export const MAX_NOTE = 500;
export const MAX_MEDICATION_NAME = 60;
export const MIN_HOURS = 0.1;
export const MAX_HOURS = 2000;

/** The first and last date the API accepts (its contract's date.range rule). */
export const MIN_DATE = '2000-01-01';
export const MAX_DATE = '2100-12-31';

/** The schedule form's bounds, the API contract's rules: interval days, steps, doses per step, a second reminder. */
export const MAX_INTERVAL_DAYS = 60;
export const MAX_SCHEDULE_STEPS = 20;
export const MAX_STEP_DOSES = 1000;
export const MAX_SECOND_REMINDER_HOURS = 48;

/** The most push devices one person may hold; mirrors MaxPushDevices in api/internal/constants/constants.go. */
export const MAX_PUSH_DEVICES = 10;

/** The weight and height bounds the API accepts (its contract's rules): 20 to 500 kg, 50 to 272 cm, each both ways. */
export const MIN_WEIGHT_GRAMS = 20_000;
export const MAX_WEIGHT_GRAMS = 500_000;
export const MIN_WEIGHT_CENTI_POUNDS = 4410;
export const MAX_WEIGHT_CENTI_POUNDS = 110_231;
export const MIN_HEIGHT_MM = 500;
export const MAX_HEIGHT_MM = 2720;
export const MIN_HEIGHT_CENTI_INCHES = 1969;
export const MAX_HEIGHT_CENTI_INCHES = 10_709;

/** The maintenance band's half-width bounds the API accepts (its contract's rules): 0.1 to 20 kg, each both ways. */
export const MIN_BAND_HALF_GRAMS = 100;
export const MAX_BAND_HALF_GRAMS = 20_000;
export const MIN_BAND_HALF_CENTI_POUNDS = 22;
export const MAX_BAND_HALF_CENTI_POUNDS = 4409;

/** The side-effect name and own-name limits the API accepts (its contract's rules). */
export const MAX_SIDE_EFFECT_NAME = 40;
export const MAX_SIDE_EFFECT_TYPES = 30;

/** The intake and daily-target bounds the API accepts (its contract's rules): protein, calories and water, each both ways. */
export const MAX_PROTEIN_GRAMS = 1000;
export const MAX_CALORIES_KCAL = 20_000;
export const MIN_WATER_ML = 1;
export const MAX_WATER_ML = 10_000;
export const MIN_WATER_CENTI_FLOZ = 4;
export const MAX_WATER_CENTI_FLOZ = 33_814;

/** The longest range a PDF covers, both ends included (the API's MaxPdfRangeDays). */
export const MAX_PDF_RANGE_DAYS = 366;

/** Why a page is not there though its entry was not deleted: the message of its 404, which the page before it says. */
export const GONE = {
	question: 'This question is no longer open.',
	dose: 'This dose is no longer due.',
	medication: 'This medication was archived on another device.',
	name: 'This name was removed on another device, so it can’t be saved.'
};
