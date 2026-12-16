import type { ServerLoadEvent } from '@sveltejs/kit';
import type { Component } from 'svelte';
import type { Clients } from '@hom3lab/tenant-kit-server';
import SessionsSection from '../components/SessionsSection.svelte';

/** A section of the account page: the kit draws it after its own, in a card titled title. */
export type AccountSection = {
	/** Unique among the sections: keys the section's data. */
	id: string;
	title: string;
	/** Drawn in the card, given what load returned as data. */
	component: Component<{ data: any }>;
	/**
	 * Runs on the server for the account page, with the API's clients for the signed-in person. This module reaches the
	 * browser too, so nothing here may import server-only code ($lib/server): call the API through api.
	 */
	load?: (event: ServerLoadEvent, api: Clients) => unknown;
};

const day = (seconds: bigint | undefined) =>
	seconds === undefined ? 'unknown' : new Date(Number(seconds) * 1000).toISOString().slice(0, 10);

/** The app's own sections of the account page, in order: the person's signed-in devices (design spec 5.3). */
export const sections: AccountSection[] = [
	{
		id: 'devices',
		title: 'Signed-in devices',
		component: SessionsSection,
		load: async (_event, api) => {
			const { sessions } = await api.session.listSessions({});
			return {
				sessions: sessions.map((s) => ({
					id: s.id,
					deviceLabel: s.deviceLabel,
					lastSeen: day(s.lastSeenAt?.seconds),
					current: s.current
				}))
			};
		}
	}
];
