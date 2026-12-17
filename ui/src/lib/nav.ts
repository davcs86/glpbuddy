import type { NavEntry } from '@hom3lab/tenant-kit-ui';

/** The app's own entries in the main navigation, after the kit's; only people with a record see them. */
export const nav: NavEntry[] = [
	{ href: '/', label: 'Home', primary: true },
	{ href: '/timeline', label: 'Timeline', primary: true },
	{ href: '/insights', label: 'Insights', primary: true },
	{ href: '/medications', label: 'Medications' },
	{ href: '/weight', label: 'Weight' },
	{ href: '/level', label: 'Level' },
	{ href: '/side-effects', label: 'Side effects' },
	{ href: '/intake', label: 'Intake' },
	{ href: '/sites', label: 'Sites' },
	{ href: '/export', label: 'Export' },
	{ href: '/recap', label: 'Recap' },
	{ href: '/notifications', label: 'Notifications' },
	{ href: '/profile', label: 'Profile' }
];

/** The administrator's own entry, for an account that manages people. */
export const manageNav: NavEntry[] = [{ href: '/manage/erase', label: 'Erase a record' }];
