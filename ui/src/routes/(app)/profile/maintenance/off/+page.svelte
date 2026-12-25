<script lang="ts">
	import { enhance } from '$app/forms';
	import { Button, FormCancel, FormFrame, PageHeader } from '@hom3lab/tenant-kit-ui';
	import { saved } from '../../../../../lib/saved.js';
</script>

<FormFrame documentTitle="Turn off maintenance">
	{#snippet chrome()}
		<PageHeader title="Turn off maintenance" back={{ href: '/profile', label: 'Profile' }} />
	{/snippet}
	<form method="POST" action="/profile/maintenance/off" class="flex flex-col gap-3.5" use:enhance={saved('Maintenance off')}>
		<p>The weight chart will show the distance to your goal again. The band is not kept.</p>
		<div class="grid grid-cols-[repeat(auto-fit,minmax(min(9.375rem,100%),1fr))] gap-2">
			<Button type="submit" size="lg">Turn off</Button>
			<FormCancel href="/profile" />
		</div>
	</form>
</FormFrame>
