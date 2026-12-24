<script lang="ts">
	import { onMount, type Snippet } from 'svelte';
	import { page } from '$app/state';
	import { AppShell, type DrawerRoutes, type NavEntry } from '@hom3lab/tenant-kit-ui';
	import { hasRecord } from '../glp.js';
	import { manageNav, nav } from '../nav.js';
	import { givenEarly, openSheet, refresh } from '../sheet.js';

	// The kit's AppShell, with glpbuddy's record entries shown only to someone who has a record (design spec 5.1),
	// and the erase-a-record entry only to someone who manages people.
	let {
		appName,
		entries,
		drawer,
		user,
		children
	}: {
		appName: string;
		entries: NavEntry[];
		drawer?: DrawerRoutes;
		user: { username: string; roles: string[] };
		children: Snippet;
	} = $props();

	// The service worker only makes the app installable (design spec 11); it caches nothing.
	onMount(() => {
		if ('serviceWorker' in navigator) navigator.serviceWorker.register('/sw.js').catch(() => {});
	});

	// Read here, before the page below hydrates; given back once it has.
	const giveBack = typeof document === 'undefined' ? undefined : givenEarly();
	onMount(() => void giveBack?.());

	// A page that says "Today" carries its person's zone. Shown again on another day there, or once a sheet over it
	// closes, it is loaded again.
	const today = () =>
		page.data.zone ? new Intl.DateTimeFormat('en-CA', { timeZone: page.data.zone }).format(Date.now()) : '';
	let loaded = '';
	$effect(() => {
		loaded = today();
	});
	async function catchUp() {
		if (document.visibilityState !== 'visible' || today() === loaded) return;
		// A load that fails would put the error page in the place of this one.
		const reached = await fetch('/healthz').then((r) => r.ok, () => false);
		if (reached && today() !== loaded) await refresh();
	}
	$effect(() => {
		if (!openSheet()) void catchUp();
	});

	const own = new Set(nav.map((e) => e.href));
	const shown = $derived([
		...entries.filter((e) => !own.has(e.href) || hasRecord(user.roles)),
		...(user.roles.includes('admin') ? manageNav : [])
	]);
</script>

<svelte:document onvisibilitychange={catchUp} />
<svelte:window ononline={catchUp} />
<AppShell {appName} entries={shown} {drawer}>
	{@render children()}
</AppShell>
