import Bell from '@lucide/svelte/icons/bell';
import ChartColumn from '@lucide/svelte/icons/chart-column';
import ChartSpline from '@lucide/svelte/icons/chart-spline';
import Download from '@lucide/svelte/icons/download';
import Eraser from '@lucide/svelte/icons/eraser';
import FileText from '@lucide/svelte/icons/file-text';
import GlassWater from '@lucide/svelte/icons/glass-water';
import House from '@lucide/svelte/icons/house';
import MapPin from '@lucide/svelte/icons/map-pin';
import Pill from '@lucide/svelte/icons/pill';
import RotateCcwClock from '@lucide/svelte/icons/rotate-ccw-clock';
import Thermometer from '@lucide/svelte/icons/thermometer';
import UserRound from '@lucide/svelte/icons/user-round';
import Weight from '@lucide/svelte/icons/weight';
import type { NavEntry } from '@hom3lab/tenant-kit-ui';

/** The app's own entries in the main navigation, after the kit's; only people with a record see them, but for Home. */
export const nav: NavEntry[] = [
	{ href: '/', label: 'Home', icon: House, primary: true },
	{ href: '/timeline', label: 'Timeline', icon: RotateCcwClock, primary: true },
	{ href: '/insights', label: 'Insights', icon: ChartColumn, primary: true },
	{ href: '/medications', label: 'Medications', icon: Pill },
	{ href: '/sites', label: 'Injection sites', icon: MapPin },
	{ href: '/weight', label: 'Weight', icon: Weight },
	{ href: '/level', label: 'Estimated level', icon: ChartSpline },
	{ href: '/side-effects', label: 'Side effects', icon: Thermometer },
	{ href: '/intake', label: 'Intake', icon: GlassWater },
	{ href: '/recap', label: 'Your recap', icon: FileText },
	{ href: '/export', label: 'Export', icon: Download },
	{ href: '/notifications', label: 'Notifications', icon: Bell },
	{ href: '/profile', label: 'Profile', icon: UserRound }
];

/** The administrator's own entry, for an account that manages people. */
export const manageNav: NavEntry[] = [{ href: '/manage/erase', label: 'Erase a record', icon: Eraser }];
