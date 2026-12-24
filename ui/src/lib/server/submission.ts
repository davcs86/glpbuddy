import { Code } from '@connectrpc/connect';
import { fail } from '@sveltejs/kit';
import { toHttpError } from '@hom3lab/tenant-kit-server';
import { SENTENCES } from '@hom3lab/tenant-kit-ui';
import { codeOf } from './glp.js';

// A form that adds an entry carries a key in its field idempotency-key; the API stores an entry once per key.

export const newKey = (): string => crypto.randomUUID();

/** The key of a posted form; one without it stores as a new form does. */
export const keyOf = (form: FormData): string => String(form.get('idempotency-key') || newKey());

export const withKey = (key: string) => ({ headers: { 'Idempotency-Key': key } });

/** Whether the API refused because the key's entry is stored with other values. */
export const alreadySaved = (err: unknown): boolean => codeOf(err) === Code.FailedPrecondition;

/** An entry that was not added: the form comes back with its values and its key, without JavaScript too. */
export function entryFailed<V>(err: unknown, values: V, key: string) {
	if (alreadySaved(err)) return fail(409, { values, key, message: SENTENCES.alreadySaved });
	const failed = toHttpError(err);
	// The session has ended: the kit asks for a sign-in.
	if (failed.status === 401) throw failed;
	// After a 504 nobody can tell.
	const lost = failed.status >= 500 && failed.status !== 504;
	return fail(failed.status, { values, key, message: lost ? SENTENCES.notSavedServerError : failed.body.message });
}
