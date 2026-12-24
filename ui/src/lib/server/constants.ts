/** The most users the administrator's erase page reads, the kit's own list size; ListUsers refuses more. */
export const USER_LIST_LIMIT = 100;

/** How far ahead of now a dose's time may be, for a clock a little fast (design system DESIGN 4.3). */
export const FUTURE_TOLERANCE_MS = 5 * 60 * 1000;

/** The most doses the dose form and Home read to find each medication's last one. */
export const PREFILL_DOSES = 200;

/** The side-effects page's ranges that end today, in days: the last 30 days, and the last 3 months. */
export const SIDE_EFFECT_RANGE_DAYS = { '30d': 30, '3m': 91 } as const;

/** The days the Intake page's "Last 7 days" covers, today included. */
export const INTAKE_LAST_DAYS = 7;

/** The cookie that names the device a browser turned reminders on for, and how long it lives (the browsers' cap). */
export const PUSH_DEVICE_COOKIE = 'glpbuddy_push_device';
export const PUSH_DEVICE_COOKIE_DAYS = 400;

/** How long an export call may take; the kit's 5 s default is too short for a PDF. */
export const EXPORT_TIMEOUT_MS = 30_000;

/** The maintenance band's half-width the sheet offers, as typed: 2 kg, or 5 lb (stones are a display of pounds). */
export const BAND_HALF_DEFAULT = { kg: '2', lb: '5' } as const;

/** The days a PDF covers by default, ending today. */
export const PDF_DEFAULT_DAYS = 90;
