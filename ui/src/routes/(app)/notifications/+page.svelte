<script lang="ts">
	import { onMount } from 'svelte';
	import { enhance } from '$app/forms';
	import { Button, once, PageHeader, toast } from '@hom3lab/tenant-kit-ui';
	import SaveAlert from '../../../lib/components/SaveAlert.svelte';
	import { savedOnPage, type Told } from '../../../lib/saved.js';
	import { appName } from '../../../lib/app.js';
	import { BLOCKED, deviceState, IOS, keyBytes, NO_BROWSER, NO_DEVICE, NOT_ON } from '../../../lib/notifications.js';

	let { data, form } = $props();

	// 'server' is the page as the server drew it, which is all there is without JavaScript.
	let mode = $state<'server' | 'unsupported' | 'ios' | 'denied' | 'ready'>('server');
	// Whether this browser holds a push subscription; unknown until it has been asked.
	let held = $state<boolean | undefined>(undefined);
	let trouble = $state('');
	/** Where the press that failed last was: this device, ntfy or a device's id. */
	let failed = $state.raw<{ at: string; told?: Told }>();
	const toldAt = (at: string) => (failed?.at === at ? failed.told : undefined);

	const registration = () => navigator.serviceWorker.ready;

	onMount(async () => {
		mode = deviceState();
		if (mode === 'ready') held = (await (await registration()).pushManager.getSubscription()) !== null;
	});

	const after = (at: string, message: string) =>
		savedOnPage({ tell: (told) => (failed = { at, told }), message, again: true });

	const turnOn = once(async (input) => {
		const { formData, cancel } = input;
		trouble = '';
		try {
			if ((await Notification.requestPermission()) !== 'granted') {
				mode = deviceState();
				return cancel();
			}
			const reg = await registration();
			const options = { userVisibleOnly: true, applicationServerKey: keyBytes(data.publicKey) };
			let sub: PushSubscription;
			try {
				sub = await reg.pushManager.subscribe(options);
			} catch (err) {
				// A subscription made with another key: drop it and subscribe with this server's.
				if (!(err instanceof DOMException && err.name === 'InvalidStateError')) throw err;
				await (await reg.pushManager.getSubscription())?.unsubscribe();
				sub = await reg.pushManager.subscribe(options);
			}
			const json = sub.toJSON();
			formData.set('endpoint', json.endpoint ?? '');
			formData.set('p256dh', json.keys?.p256dh ?? '');
			formData.set('auth', json.keys?.auth ?? '');
		} catch {
			trouble = NOT_ON;
			return cancel();
		}
		const saved = await after('this', 'Reminders on for this device')(input);
		return async (answer) => {
			if (answer.result.type === 'redirect' && answer.result.location === '/notifications') held = true;
			await saved?.(answer);
		};
	});

	async function copy() {
		await navigator.clipboard.writeText(data.topic);
		toast('Topic copied');
	}
</script>

<svelte:head><title>Notifications · {appName}</title></svelte:head>

<div class="flex max-w-180 flex-col gap-4.5 xl:mx-auto xl:w-230 xl:max-w-none xl:pr-50">
	<PageHeader class="mb-0" title="Notifications" />
	{#if !data.push}
		<p>Reminders by notification are not set up on this server. Due doses still show on Home.</p>
	{:else}
		<section class="flex flex-col gap-2" aria-labelledby="this-device">
			<h2 id="this-device" class="font-heading text-lg">This device</h2>
			{#if mode === 'ios'}
				<p>{IOS}</p>
			{:else if mode === 'denied'}
				<p>{BLOCKED}</p>
			{:else if mode === 'unsupported' || (mode === 'server' && !data.thisDevice)}
				<p>{NO_BROWSER}</p>
			{:else if mode === 'server' || (held && data.thisDevice)}
				<form method="POST" action="?/off" class="flex flex-wrap items-center justify-between gap-3" use:enhance={after('this', 'Reminders off for this device')}>
					<p class="font-semibold">On · {data.thisDevice?.label}</p>
					<Button type="submit" variant="outline">Turn off</Button>
				</form>
			{:else if held !== undefined}
				<form method="POST" action="?/on" class="flex flex-wrap items-center justify-between gap-3" use:enhance={turnOn}>
					<p class="font-semibold">Off</p>
					<Button type="submit">Turn on reminders on this device</Button>
				</form>
			{/if}
			<SaveAlert told={toldAt('this')} refusal={trouble || form?.message} />
			<p>A reminder says "Dose due" and nothing more. It never shows a medication or an amount.</p>
		</section>
		<section class="flex flex-col gap-2" aria-labelledby="devices">
			<h2 id="devices" class="font-heading text-lg">Your devices</h2>
			{#if data.devices.length === 0}
				<p>{NO_DEVICE}</p>
			{:else}
				<ul class="flex flex-col divide-y">
					{#each data.devices as d (d.id)}
						<!-- Where the width is small for the text (360 px with 200 %), Remove stands under the device. -->
						<li class="@container">
							<form
								method="POST"
								action="?/remove"
								class="grid min-h-14 grid-cols-[minmax(0,1fr)_auto] items-center gap-3 py-2 @max-[15rem]:grid-cols-1 @max-[15rem]:justify-items-start"
								use:enhance={after(d.id, 'Device removed')}
							>
								<input type="hidden" name="id" value={d.id} />
								<p class="wrap-anywhere">{d.text}{d.id === data.thisDevice?.id ? ' · This device' : ''}</p>
								<Button type="submit" variant="outline">Remove<span class="sr-only"> {d.label}</span></Button>
							</form>
							<SaveAlert told={toldAt(d.id)} />
						</li>
					{/each}
				</ul>
			{/if}
		</section>
	{/if}
	<div class="flex flex-wrap items-center justify-between gap-3">
		<p>Which doses remind you is set on each medication’s schedule.</p>
		<Button href="/medications" variant="outline">Medications</Button>
	</div>
	{#if data.ntfy}
		<section class="flex flex-col gap-2" aria-labelledby="ntfy">
			<h2 id="ntfy" class="font-heading text-lg">ntfy</h2>
			<p>ntfy is a separate app that can show the same reminder. Anyone who has the topic can see it.</p>
			{#if data.topic === ''}
				<form method="POST" action="?/ntfy_on" class="flex flex-wrap items-center justify-between gap-3" use:enhance={after('ntfy', 'ntfy on')}>
					<p class="font-semibold">Off</p>
					<Button type="submit" variant="outline">Turn on</Button>
				</form>
			{:else}
				<p class="font-semibold wrap-anywhere">On: server {data.server} · topic {data.topic}</p>
				<div class="flex flex-wrap gap-2">
					{#if mode !== 'server'}
						<Button type="button" variant="outline" onclick={copy}>Copy</Button>
					{/if}
					<form method="POST" action="?/ntfy_new" use:enhance={after('ntfy', 'New topic made')}>
						<Button type="submit" variant="outline">New topic</Button>
					</form>
					<form method="POST" action="?/ntfy_off" use:enhance={after('ntfy', 'ntfy off')}>
						<Button type="submit" variant="outline">Turn off</Button>
					</form>
				</div>
				<p class="text-muted-foreground">
					After a new topic, subscribe to it in the ntfy app. The old one gets no more reminders.
				</p>
			{/if}
			<SaveAlert told={toldAt('ntfy')} />
		</section>
	{/if}
</div>
