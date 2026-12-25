<script lang="ts">
	import { enhance } from '$app/forms';
	import { Button, Card, FormErrorSummary, PageHeader } from '@hom3lab/tenant-kit-ui';
	import EntryList from '../../lib/components/EntryList.svelte';
	import EntryRow from '../../lib/components/EntryRow.svelte';
	import LevelChart from '../../lib/components/LevelChart.svelte';
	import NumberedLine from '../../lib/components/NumberedLine.svelte';
	import ProfileFields from '../../lib/components/ProfileFields.svelte';
	import SaveAlert from '../../lib/components/SaveAlert.svelte';
	import ZoneLine from '../../lib/components/ZoneLine.svelte';
	import { QUESTION_TITLE, savedOnPage, type Told } from '../../lib/saved.js';
	import { OPERATOR_SENTENCE } from '../../lib/glp.js';
	import { appName } from '../../lib/app.js';
	import { summaryOf } from '../../lib/errors.js';

	let { data, form } = $props();
	const uid = $props.id();
	const summary = $derived(summaryOf(uid, form?.errors));
	let told = $state.raw<Told>();
	const empty = { displayName: '', timeZone: '', weightUnit: 'kg', heightUnit: 'cm', waterUnit: 'ml' };
</script>

<svelte:head><title>Home · {appName}</title></svelte:head>

<div class="flex max-w-180 flex-col gap-4.5 xl:mx-auto xl:w-230 xl:max-w-none">
	{#if data.mode === 'manager'}
		<PageHeader class="mb-0" title="Home" />
		<Card.Root>
			<Card.Content class="flex flex-col gap-2">
				<p>This account manages people. It has no record of its own.</p>
				<Button href="/admin/users" variant="secondary">Manage people</Button>
			</Card.Content>
		</Card.Root>
	{:else if data.mode === 'no-role'}
		<PageHeader class="mb-0" title="Home" />
		<Card.Root>
			<Card.Content><p>This account has no role yet. Ask an administrator to give you one.</p></Card.Content>
		</Card.Root>
	{:else if data.mode === 'welcome'}
		<PageHeader class="mb-0" title="Welcome to glpbuddy" description="Signed in as {data.user.username}" />
		<Card.Root class="max-w-112">
			<Card.Header><Card.Title>Who can see what you record</Card.Title></Card.Header>
			<Card.Content class="flex flex-col gap-2">
				<p>Only you, inside glpbuddy. Administrators manage accounts and cannot open records.</p>
				<p>{OPERATOR_SENTENCE}</p>
			</Card.Content>
		</Card.Root>
		<form
			method="POST"
			action="?/welcome"
			class="flex max-w-112 flex-col gap-3.5"
			novalidate
			use:enhance={savedOnPage({ tell: (t) => (told = t) })}
		>
			<FormErrorSummary errors={summary} />
			<ProfileFields {uid} values={form?.values ?? empty} errors={form?.errors} zones={data.zones} welcome />
			<SaveAlert {told} />
			<Button type="submit" size="lg">Start</Button>
		</form>
	{:else}
		<PageHeader class="mb-0" title="Home" />
		<!-- From xl the wrapper is column 2 and spans every row of column 1; the last row is 1fr and rows have no gap, so the
		     taller column opens no hole in the other. -->
		<div class="grid grid-cols-1 gap-4.5 xl:grid-cols-2 xl:grid-rows-[repeat(4,auto)_1fr] xl:gap-x-6 xl:gap-y-0 xl:*:mb-4.5">
			{#if data.questions.length > 0}
				<Card.Root>
					<Card.Header><Card.Title level={2}>{QUESTION_TITLE}</Card.Title></Card.Header>
					<Card.Content class="flex flex-col gap-3.5">
						{#each data.questions as q (q.id)}
							<div class="flex flex-col gap-2">
								<p class="wrap-anywhere">
									Your {q.medication} dose on {q.date} was {q.words} than planned. Keep your usual day, or count from that
									dose?
								</p>
								<Button href="/doses/{q.id}/question" variant="outline" data-drawer={QUESTION_TITLE}>
									Answer<span class="sr-only"> {q.medication}</span>
								</Button>
							</div>
						{/each}
					</Card.Content>
				</Card.Root>
			{/if}
			{#if data.nextDoses.length > 0}
				<Card.Root>
					<Card.Header><Card.Title level={2}>Next dose</Card.Title></Card.Header>
					<Card.Content class="flex flex-col divide-y">
						{#each data.nextDoses as n, i (n.medicationId)}
							<div class="flex flex-col gap-2 py-3.5 first:pt-0 last:pb-0">
								<p class="wrap-anywhere">
									<span class="font-semibold">{n.name}</span>{n.next ? ` · ${n.next.amount}` : ''}
								</p>
								{#if data.lastDoses[n.medicationId]}
									<p class="text-muted-foreground">{data.lastDoses[n.medicationId]}</p>
								{/if}
								{#if n.next}
									<p>{n.next.line}</p>
								{:else if n.paused}
									<p>Paused</p>
								{:else if !n.scheduled}
									<p>No schedule</p>
								{/if}
								<div class="grid grid-cols-[repeat(auto-fit,minmax(min(9.375rem,100%),1fr))] gap-2">
									<Button
										href="/doses/new?medication={n.medicationId}"
										variant={i === 0 ? 'default' : 'outline'}
										data-drawer="Log dose"
									>
										Log dose<span class="sr-only"> {n.name}</span>
									</Button>
									{#if n.next}
										<Button
											href="/medications/{n.medicationId}/schedule/occurrences/{n.next.id}/skip"
											variant="outline"
											data-drawer="Skip this dose"
										>
											Skip this dose<span class="sr-only"> {n.name}</span>
										</Button>
									{:else if !n.scheduled}
										<Button
											href="/medications/{n.medicationId}/schedule"
											variant="outline"
											data-drawer="Schedule for {n.name}"
										>
											Set a schedule<span class="sr-only"> {n.name}</span>
										</Button>
									{/if}
								</div>
							</div>
						{/each}
					</Card.Content>
				</Card.Root>
			{/if}
			{#if !data.hasMedication}
				<Card.Root>
					<Card.Content class="flex flex-col gap-2">
						<p>Add your medication to start.</p>
						<Button href="/medications/new" data-drawer="Add medication">
							Add your medication
						</Button>
					</Card.Content>
				</Card.Root>
			{/if}
			{#if data.suggested}
				<Card.Root>
					<Card.Header><Card.Title level={2}>Suggested site</Card.Title></Card.Header>
					<Card.Content class="flex flex-col gap-2">
						<p>
							<span class="font-semibold">{data.suggested.label}</span> ·
							{data.suggested.lastUsed ? `last used ${data.suggested.lastUsed}` : 'not used yet'}
						</p>
						<Button href="/sites" variant="outline">See all sites</Button>
					</Card.Content>
				</Card.Root>
			{/if}
			<div class="flex min-w-0 flex-col gap-4.5 xl:col-start-2 xl:row-start-1 xl:row-end-6">
				{#if data.level && data.level.curves.length > 0}
					<Card.Root>
						<Card.Header><Card.Title level={2}>Estimated level now</Card.Title></Card.Header>
						<Card.Content class="@container flex flex-col gap-2">
							<div id="home-level" class="flex flex-col gap-1">
								{#each data.level.curves as c (c.key)}
									<NumberedLine number={c.number} text={c.now} />
								{/each}
							</div>
							<LevelChart
								zone={data.level.zone}
								from={data.level.from}
								to={data.level.to}
								now={data.level.now}
								curves={data.level.curves}
								percent={data.level.percent}
								label={data.level.curves.some((c) => c.points.some((p) => p.planned))
									? 'Estimated level over the last interval and the next'
									: 'Estimated level over the last interval'}
								describedby="home-level"
								compact
							/>
							<p class="text-muted-foreground">{data.level.disclaimer}</p>
							{#if data.level.customDisclaimer}
								<p class="text-muted-foreground">{data.level.customDisclaimer}</p>
							{/if}
							<Button href="/level" variant="outline">Estimated level</Button>
						</Card.Content>
					</Card.Root>
				{/if}
				<Card.Root>
					<Card.Header><Card.Title level={2}>Weight</Card.Title></Card.Header>
					<Card.Content class="flex flex-col gap-2">
						{#if data.weight}
							<p>{data.weight.latest}</p>
							{#if data.weight.changes}
								<p>{data.weight.changes}</p>
							{/if}
						{:else}
							<p>No weight yet</p>
						{/if}
						<Button href="/weight/new" variant="outline" data-drawer="Add weight">Add weight</Button>
					</Card.Content>
				</Card.Root>
				<Card.Root>
					<Card.Header><Card.Title level={2}>Today</Card.Title></Card.Header>
					<Card.Content class="flex flex-col gap-2">
						{#each data.intake as row (row.kind)}
							<div class="flex items-center justify-between gap-3">
								<span class="min-w-0 wrap-anywhere">{row.text}</span>
								<Button
									href={row.href}
									variant="outline"
									size="icon"
									aria-label={row.add}
									title={row.add}
									data-drawer={row.add}
								>
									<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true">
										<path d="M12 5v14M5 12h14" />
									</svg>
								</Button>
							</div>
						{/each}
					</Card.Content>
				</Card.Root>
			</div>
			{#if data.latest.length > 0}
				<Card.Root>
					<Card.Header><Card.Title level={2}>Latest entries</Card.Title></Card.Header>
					<Card.Content class="flex flex-col gap-2">
						<EntryList>
							{#each data.latest as d (d.id)}
								{#if d.kind === 'dose'}
									<EntryRow
										href="/doses/{d.id}"
										title="Edit dose"
										time={d.when}
										text="Dose · {d.medication} {d.amount}{d.siteLabel ? ` · ${d.siteLabel}` : ''}"
									/>
								{:else if d.kind === 'weight'}
									<EntryRow href="/weight/{d.id}" title="Edit weight" time={d.when} text="Weight · {d.value}" />
								{:else if d.kind === 'side_effect'}
									<EntryRow
										href="/side-effects/{d.id}"
										title="Edit side effect"
										time={d.when}
										text="Side effect · {d.effect}{d.severity ? ` · ${d.severity}` : ''}"
									/>
								{:else if d.kind === 'intake'}
									<EntryRow
										href="/intake/{d.id}"
										title="Edit {d.label.toLowerCase()}"
										time={d.when}
										text="{d.label} · {d.value}"
									/>
								{:else}
									<EntryRow time={d.when} text="Skipped · {d.medication} {d.amount}" />
								{/if}
							{/each}
						</EntryList>
						<Button href="/timeline" variant="outline">Timeline</Button>
					</Card.Content>
				</Card.Root>
			{/if}
		</div>
		{#if data.latest.length > 0 || data.nextDoses.some((n) => n.next)}<ZoneLine zone={data.zone} />{/if}
	{/if}
</div>
