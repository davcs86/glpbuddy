import { toHttpError } from '@hom3lab/tenant-kit-server';
import { Code, ConnectError } from '@connectrpc/connect';
import { error, fail, redirect, type RequestEvent } from '@sveltejs/kit';
import { GONE, MAX_SIDE_EFFECT_NAME, MAX_SIDE_EFFECT_TYPES } from '../../../../lib/glp.js';
import { glp, profileOrRedirect } from '../../../../lib/server/glp.js';
import { ownNames } from '../../../../lib/server/sideEffects.js';
import type { Actions, PageServerLoad } from './$types';

// Your own names (the side effects page spec): add, rename, remove, each one change to the whole list.
export const load: PageServerLoad = async (event) => {
	await profileOrRedirect(event);
	const names = await ownNames(event);
	return { names, full: names.length >= MAX_SIDE_EFFECT_TYPES };
};

const MESSAGES: Record<string, string> = {
	side_effect_name_taken: 'You already have this name.',
	side_effect_name_in_use: 'You have entries with this name.'
};

const refuse = (action: string, id: string, name: string, message: string) =>
	fail(400, { action, id, name, message });

/** The typed name, or the rule it breaks. */
function readName(form: FormData): { name: string } | { message: string } {
	const raw = form.get('name');
	const name = typeof raw === 'string' ? raw.trim() : '';
	if (name === '') return { message: 'Enter a name' };
	if ([...name].length > MAX_SIDE_EFFECT_NAME) return { message: `Use at most ${MAX_SIDE_EFFECT_NAME} characters` };
	return { name };
}

/** Saves the names change(s) make to the current list; the API's refusals by name become their sentences. */
async function change(
	event: RequestEvent,
	action: string,
	id: string,
	typed: string,
	edit: (types: { id: string; name: string }[]) => { id: string; name: string }[] | string
) {
	const types = await ownNames(event);
	const next = edit(types);
	if (typeof next === 'string') return refuse(action, id, typed, next);
	try {
		await glp(event).putSideEffectTypes({ types: next });
	} catch (err) {
		const message = err instanceof ConnectError && err.code === Code.InvalidArgument ? MESSAGES[err.rawMessage] : '';
		if (message) return refuse(action, id, typed, message);
		throw toHttpError(err);
	}
	redirect(303, '/side-effects/names');
}

export const actions: Actions = {
	add: async (event) => {
		const form = await event.request.formData();
		const read = readName(form);
		const typed = String(form.get('name') ?? '');
		if ('message' in read) return refuse('add', '', typed, read.message);
		return change(event, 'add', '', typed, (types) =>
			types.length >= MAX_SIDE_EFFECT_TYPES
				? `You can have up to ${MAX_SIDE_EFFECT_TYPES} names of your own.`
				: [...types, { id: '', name: read.name }]
		);
	},
	rename: async (event) => {
		const form = await event.request.formData();
		const id = String(form.get('id') ?? '');
		const read = readName(form);
		const typed = String(form.get('name') ?? '');
		if ('message' in read) return refuse('rename', id, typed, read.message);
		return change(event, 'rename', id, typed, (types) => {
			// Removed on another device.
			if (!types.some((t) => t.id === id)) error(404, GONE.name);
			return types.map((t) => (t.id === id ? { id, name: read.name } : t));
		});
	},
	remove: async (event) => {
		const id = String((await event.request.formData()).get('id') ?? '');
		return change(event, 'remove', id, '', (types) => types.filter((t) => t.id !== id));
	}
};
