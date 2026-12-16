/** The most users the administrator's erase page reads, the kit's own list size; ListUsers refuses more. */
export const USER_LIST_LIMIT = 100;

/** How far ahead of now a dose's time may be, for a clock a little fast (design system DESIGN 4.3). */
export const FUTURE_TOLERANCE_MS = 5 * 60 * 1000;

/** The most doses the dose form reads to prefill each medication's last amount. */
export const PREFILL_DOSES = 200;
