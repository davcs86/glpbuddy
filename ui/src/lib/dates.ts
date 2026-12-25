/** An entry's date and time fields, the zone they are in, and the instant they were drawn from in ms; '' for a new one. */
export type When = { date: string; time: string; zone: string; at: string };

/** An instant (a Date, its milliseconds, or ISO 8601), or a calendar date ("2026-12-22"), that day in every zone. */
export type DateLike = Date | number | string;

type Wall = { year: number; month: number; day: number; time: string };

const CALENDAR_DATE = /^\d{4}-\d{2}-\d{2}$/;
// Our own names, so that a server and a browser with other language data write the same.
const MONTHS = 'Jan Feb Mar Apr May Jun Jul Aug Sep Oct Nov Dec'.split(' ');
const DAY = 24 * 60 * 60 * 1000;
/** How many days back a time of an earlier year keeps its clock. */
const RECENT_DAYS = 30;

function wall(at: DateLike, zone: string): Wall {
	const parts = new Intl.DateTimeFormat('en-US', {
		timeZone: typeof at === 'string' && CALENDAR_DATE.test(at) ? 'UTC' : zone,
		year: 'numeric',
		month: 'numeric',
		day: 'numeric',
		hour: '2-digit',
		minute: '2-digit',
		hourCycle: 'h23'
	}).formatToParts(new Date(at));
	const part = (type: string) => parts.find((p) => p.type === type)?.value ?? '';
	return {
		year: Number(part('year')),
		month: Number(part('month')),
		day: Number(part('day')),
		time: `${part('hour')}:${part('minute')}`
	};
}

/** Whole days from now's day to at's: 0 today, -1 yesterday. */
const daysFrom = (at: Wall, now: Wall) =>
	(Date.UTC(at.year, at.month - 1, at.day) - Date.UTC(now.year, now.month - 1, now.day)) / DAY;

const label = (at: Wall, now: Wall) =>
	`${at.day} ${MONTHS[at.month - 1]}${at.year === now.year ? '' : ` ${at.year}`}`;

/** The clock time in zone: "09:37". */
export const clock = (instant: DateLike, zone: string): string => wall(instant, zone).time;

/** The day in zone: "22 Dec", with its year where that is not the year of now. */
export const dayLabel = (at: DateLike, now: Date | number, zone: string): string =>
	label(wall(at, zone), wall(now, zone));

/** The heading of a day in a list: "Today", "Yesterday", "Tomorrow", else its dayLabel. */
export function dayHeading(at: DateLike, now: Date | number, zone: string): string {
	const [day, today] = [wall(at, zone), wall(now, zone)];
	const words = new Map([
		[-1, 'Yesterday'],
		[0, 'Today'],
		[1, 'Tomorrow']
	]);
	return words.get(daysFrom(day, today)) ?? label(day, today);
}

/** When an entry was: "09:37" today, "Yesterday 09:37", "22 Dec, 09:37" this year; of an earlier year "31 Dec 2026, 09:37"
 * up to 30 days back and "22 Nov 2026" before that. One of a later year is still to come, and keeps its time. */
export function when(instant: DateLike, now: Date | number, zone: string): string {
	const [at, today] = [wall(instant, zone), wall(now, zone)];
	const days = daysFrom(at, today);
	if (days === 0) return at.time;
	if (days === -1) return `Yesterday ${at.time}`;
	return at.year < today.year && days < -RECENT_DAYS ? label(at, today) : `${label(at, today)}, ${at.time}`;
}
