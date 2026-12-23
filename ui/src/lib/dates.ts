/** A calendar date ("2026-12-18") without its year when that is this year's in zone: "18 Dec", "18 Dec 2025". */
export function formatShortDay(date: string, zone: string): string {
	const thisYear = new Intl.DateTimeFormat('en-GB', { timeZone: zone, year: 'numeric' }).format(Date.now());
	return new Intl.DateTimeFormat('en-GB', {
		timeZone: 'UTC',
		day: 'numeric',
		month: 'short',
		year: date.startsWith(thisYear) ? undefined : 'numeric'
	}).format(Date.parse(`${date}T12:00:00Z`));
}
