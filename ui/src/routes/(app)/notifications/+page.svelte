<script lang="ts">
	import { onMount } from 'svelte';
	import { enhance, type SubmitFunction } from '$app/forms';
	import { Alert, Button, PageHeader, toast } from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../lib/app.js';
	import { BLOCKED, deviceState, IOS, keyBytes, NO_BROWSER, NO_DEVICE, NOT_ON } from '../../../lib/notifications.js';

	let { data, form } = $props();

	// 'server' is the page as the server drew it, which is all there is without JavaScript.
	let mode = $state<'server' | 'unsupported' | 'ios' | 'denied' | 'ready'>('server');
	// Whether this browser holds a push subscription; unknown until it has been asked.
	let held = $state<boolean | undefined>(undefined);
	let trouble = $state('');

	const registration = () => navigator.serviceWorker.ready;

	onMount(async () => {
		mode = deviceState();
		if (mode === 'ready') held = (await (await registration()).pushManager.getSubscription()) !== null;
	});

	const after: SubmitFunction = () => async ({ result, update }) => {
		await update({ reset: false });
		if (result.type === 'success' && typeof result.data?.toast === 'string') toast(result.data.toast);
	};

	const turnOn: SubmitFunction = async ({ formData, cancel }) => {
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
		return async ({ result, update }) => {
			await update({ reset: false });
			if (result.type === 'success') {
				held = true;
				if (typeof result.data?.toast === 'string') toast(result.data.toast);
			}
		};
	};

	const turnOff: SubmitFunction = async (input) => {
		try {
			await (await (await registration()).pushManager.getSubscription())?.unsubscribe();
			held = false;
		} catch {
			// The server's row goes either way.
		}
		return after(input);
	};

	async function copy() {
		await navigator.clipboard.writeText(data.topic);
		toast('Topic copied');
	}
</script>

<svelte:head><title>Notifications · {appName}</title></svelte:head>

<div class="flex max-w-180 flex-col gap-4.5">
	<PageHeader title="Notifications" />
	{#if !data.push}
		<p>Reminders by notification are not set up on this server. Due doses still show on Home.</p>
	{:else}
		<section class="flex flex-col gap-2" aria-labelledby="this-device">
			<h2 id="this-device" class="font-heading text-lg">This device</h2>
			{#if form?.message || trouble}
				<Alert.Root role="alert"><Alert.Description>{trouble || form?.message}</Alert.Description></Alert.Root>
			{/if}
			{#if mode === 'ios'}
				<p>{IOS}</p>
			{:else if mode === 'denied'}
				<p>{BLOCKED}</p>
			{:else if mode === 'unsupported' || (mode === 'server' && !data.thisDevice)}
				<p>{NO_BROWSER}</p>
			{:else if mode === 'server' || (held && data.thisDevice)}
				<form method="POST" action="?/off" class="flex flex-wrap items-center justify-between gap-3" use:enhance={turnOff}>
					<p class="font-semibold">On · {data.thisDevice?.label}</p>
					<Button type="submit" variant="outline">Turn off</Button>
				</form>
			{:else if held !== undefined}
				<form method="POST" action="?/on" class="flex flex-wrap items-center justify-between gap-3" use:enhance={turnOn}>
					<p class="font-semibold">Off</p>
					<Button type="submit" class="h-auto min-h-11 max-w-full whitespace-normal">Turn on reminders on this device</Button>
				</form>
			{/if}
			<p>A reminder says "Dose due" and nothing more. It never shows a medication or an amount.</p>
		</section>
		<section class="flex flex-col gap-2" aria-labelledby="devices">
			<h2 id="devices" class="font-heading text-lg">Your devices</h2>
			{#if data.devices.length === 0}
				<p>{NO_DEVICE}</p>
			{:else}
				<ul class="flex flex-col divide-y">
					{#each data.devices as d (d.id)}
						<li>
							<form
								method="POST"
								action="?/remove"
								class="flex min-h-14 flex-wrap items-center justify-between gap-3 py-2"
								use:enhance={after}
							>
								<input type="hidden" name="id" value={d.id} />
								<p class="min-w-0 wrap-anywhere">{d.text}</p>
								<Button type="submit" variant="ghost">Remove<span class="sr-only"> {d.label}</span></Button>
							</form>
						</li>
					{/each}
				</ul>
			{/if}
		</section>
	{/if}
	<div class="flex flex-wrap items-center justify-between gap-3">
		<p>Which doses remind you is set on each medication's schedule.</p>
		<Button href="/medications" variant="outline">Medications</Button>
	</div>
	{#if data.ntfy}
		<section class="flex flex-col gap-2" aria-labelledby="ntfy">
			<h2 id="ntfy" class="font-heading text-lg">ntfy</h2>
			{#if data.topic === ''}
				<form method="POST" action="?/ntfy_on" class="flex flex-wrap items-center justify-between gap-3" use:enhance={after}>
					<p class="font-semibold">Off</p>
					<Button type="submit">Turn on</Button>
				</form>
			{:else}
				<p class="font-semibold wrap-anywhere">On: server {data.server} · topic {data.topic}</p>
				<div class="flex flex-wrap gap-2">
					{#if mode !== 'server'}
						<Button type="button" variant="outline" onclick={copy}>Copy</Button>
					{/if}
					<form method="POST" action="?/ntfy_new" use:enhance={after}>
						<Button type="submit" variant="outline">New topic</Button>
					</form>
					<form method="POST" action="?/ntfy_off" use:enhance={after}>
						<Button type="submit" variant="outline">Turn off</Button>
					</form>
				</div>
			{/if}
		</section>
	{/if}
</div>
