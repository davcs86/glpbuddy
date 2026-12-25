<script lang="ts">
	import { onMount, type Snippet } from 'svelte';
	import { beforeNavigate, goto, invalidate, preloadData } from '$app/navigation';
	import { page } from '$app/state';
	import { AppShell, DrawerHost, drawerRoutes, loadAgain, toast, type DrawerRoutes, type NavEntry } from '@hom3lab/tenant-kit-ui';
	import { givenEarly } from '../early.js';
	import { hasRecord } from '../glp.js';
	import { manageNav, nav } from '../nav.js';
	import { goneBecause, sheetOpen } from '../saved.js';

	// The kit's AppShell, with glpbuddy's record entries, but Home, shown only to someone who has a record (design
	// spec 5.1), and the erase-a-record entry only to someone who manages people.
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
	function catchUp() {
		if (document.visibilityState === 'visible' && today() !== loaded) loadAgain();
	}
	$effect(() => {
		if (!sheetOpen()) catchUp();
	});

	// The kit's DrawerHost drops the answer SvelteKit keeps of a sheet's last opening (since 1.10.0), but not while a load
	// of the page is owed. This covers that: dropped once the sheet is open, or the next opening would show it.
	$effect(() => {
		if (sheetOpen()) void invalidate(() => false, true);
	});

	// The record forms, which every page of the record opens in a sheet over itself; the shell's own host has the kit's.
	const forms = drawerRoutes(
		import.meta.glob([
			'/src/routes/*/{doses,intake,medications,side-effects,weight}/*/+page.svelte',
			'/src/routes/*/doses/*/question/+page.svelte',
			'/src/routes/*/medications/*/schedule/**/+page.svelte',
			'/src/routes/*/profile/maintenance/**/+page.svelte'
		])
	);

	// A form page that does not open in its sheet is visited by the kit. For an entry that is gone the page stays instead.
	const ENTRY =
		/^\/(doses|intake|medications|side-effects|weight)\/[^/]+(\/question|\/schedule(\/occurrences\/[^/]+\/skip)?)?$/;
	let visited = '';
	beforeNavigate(({ type, shallow, from, to, cancel }) => {
		const href = to?.url.href ?? '';
		if (type !== 'goto' || shallow || href === visited || !to || !ENTRY.test(to.url.pathname)) return;
		// A form that comes back to its own page loads it again.
		if (to.url.pathname === from?.url.pathname) return;
		cancel();
		void preloadData(href).then((result) => {
			if (result.type === 'error' && result.status === 404) {
				toast.failure(goneBecause(result.error));
				loadAgain();
				return;
			}
			visited = href;
			return goto(href).finally(() => (visited = ''));
		});
	});

	// Without a profile every page of the record leads back to Welcome. Only Home's load says so, so it is kept: here, and
	// not in a module, which every person of the server would share.
	const isWelcome = () => page.data.mode === 'welcome';
	let welcome = $state(isWelcome());
	$effect.pre(() => {
		if (page.data.mode) welcome = isWelcome();
	});

	const own = new Set(nav.map((e) => e.href).filter((href) => href !== '/'));
	// Someone without a record who manages people has Users as a tab beside Home (design spec 5.1).
	const asTab = (e: NavEntry) => (e.href === '/admin/users' && !hasRecord(user.roles) ? { ...e, primary: true } : e);
	const shown = $derived([
		...entries.filter((e) => !own.has(e.href) || (hasRecord(user.roles) && !welcome)).map(asTab),
		...(user.roles.includes('admin') ? manageNav : [])
	]);
</script>

<svelte:document onvisibilitychange={catchUp} />
<AppShell {appName} entries={shown} {drawer}>
	{@render children()}
</AppShell>
<DrawerHost routes={forms} />
