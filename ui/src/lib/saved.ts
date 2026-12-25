import type { ActionResult, SubmitFunction } from '$app/forms';
import { page } from '$app/state';
import {
	failedSave,
	loadAgain,
	once,
	postAction,
	saveFailure,
	savedAs,
	stillAt,
	toast,
	type SaveFailure,
	type SavedOptions
} from '@hom3lab/tenant-kit-ui';
import { GONE } from './glp.js';

// What glpbuddy's forms do beside the kit's savedAs and once.

/** What an alert or a toast says of a save that did not happen, and the step it offers, if there is one. */
export type Told = Pick<SaveFailure, 'title' | 'sentence' | 'offer'>;

const TITLE = 'Couldn’t save.';

/** What is said of an entry that is gone, on opening it and on deleting it; and on saving it. */
const DELETED = 'This entry was deleted on another device.';
const DELETED_UNSAVED = 'This entry was deleted on another device, so it can’t be saved.';
const deleted = (action: URL) => (/^\?\/(delete|remove)\b/.test(action.search) ? DELETED : DELETED_UNSAVED);
const isGone = (result: ActionResult): result is Extract<ActionResult, { type: 'error' }> =>
	result.type === 'error' && result.status === 404;
/** What is said of a 404: its own reason, or else that the entry was deleted. */
export const goneBecause = (error: App.Error, sentence = DELETED) =>
	Object.values(GONE).find((reason) => reason === error.message) ?? sentence;

/** Whether a form page is open in a sheet over the page. */
export const sheetOpen = () => (page.state as { drawer?: unknown } | undefined)?.drawer !== undefined;

/** Why a form was refused: its first message. */
function reason(data: Record<string, any> = {}): string {
	return String(Object.values(data.errors ?? data.maintenance?.errors ?? {})[0] ?? data.message ?? '');
}

/** once, but a refusal that comes after its form was left says why (docs/plans/ui/README.md), and after a 409 the page
 * under the form loads again: the entry was changed elsewhere, or is stored already. */
function sent(submit: SubmitFunction): SubmitFunction {
	return once(async (input) => {
		const here = stillAt(input.formElement);
		const inSheet = sheetOpen();
		const after = await submit(input);
		return async (answer) => {
			const { result } = answer;
			const refused = result.type === 'failure' && !saveFailure(result, true);
			const left = refused && !(await here());
			const why = result.type === 'failure' ? reason(result.data) : '';
			if (result.type === 'failure' && result.status === 409 && (inSheet || left)) loadAgain();
			if (!left) await after?.(answer);
			// "Add a step" is no save: it answers without a reason.
			else if (why) toast.failure({ title: TITLE, sentence: why });
		};
	});
}

/** The submit function of a form page, in its sheet or not. A 404 keeps the form and what was typed, says that the entry
 * was deleted, and loads the page under a sheet, or the one they are on now, again. */
export const saved = (options: string | SavedOptions): SubmitFunction =>
	sent(async (input) => {
		const here = stillAt(input.formElement);
		const inSheet = sheetOpen();
		const sentence = deleted(input.action);
		const after = await savedAs(options)(input);
		return async (answer) => {
			if (!isGone(answer.result)) return after?.(answer);
			const open = await here();
			const why = goneBecause(answer.result.error, sentence);
			if (open) failedSave({ outcome: 'conflict', title: TITLE, sentence: why });
			else toast.failure(why);
			if (inSheet || !open) loadAgain();
		};
	});

/** The late-or-early question's title (the home page spec's row heading). */
export const QUESTION_TITLE = 'A question about a dose';

const QUESTION = /^\/doses\/[^/]+\/question$/;

/** Opens a form page in its sheet, as a click on a link to it does: the app's DrawerHost listens for one. */
function openSheet(href: string, title: string) {
	const link = document.createElement('a');
	link.href = href;
	link.dataset.drawer = title;
	document.body.append(link);
	link.click();
	link.remove();
}

/** saved('Dose logged'); in a sheet, a dose that asks the late-or-early question opens it next, over the same page,
 * unless its person has gone on: it stays on Home. */
export const doseLogged = (): SubmitFunction =>
	sent(async (input) => {
		const here = stillAt(input.formElement);
		const inSheet = sheetOpen();
		const after = await savedAs('Dose logged')(input);
		return async (answer) => {
			const { result } = answer;
			const asks = inSheet && result.type === 'redirect' && QUESTION.test(result.location) && (await here());
			await after?.(answer);
			if (asks) openSheet(result.location, QUESTION_TITLE);
		};
	});

/** The action that brings the state before a save back, and what it posts. */
type Undo = { action: string; data: Record<string, string> };

/** The toast of a save on a page, with an Undo that posts once and then loads the page again, as savedAs has it. */
function toastUndo(message: string, { action, data }: Undo) {
	let posted = false;
	const undo = async () => {
		const online = navigator.onLine;
		const result = await postAction(action, data);
		const failure = saveFailure(result, online);
		const lost = failure?.outcome === 'no-answer';
		if (lost || result.type === 'success' || (result.type === 'redirect' && !failure)) loadAgain();
		// Without an answer a second Undo could do it twice.
		if (failure) toast.failure(failure, { retry: lost || failure.offer ? undefined : () => void undo() });
		else if (result.type === 'failure') toast.failure({ title: TITLE, sentence: reason(result.data) });
		else toast('Undone');
	};
	const onClick = () => {
		if (!posted) void undo();
		posted = true;
	};
	toast(message, { action: { label: 'Undo', onClick } });
}

/** How a form of a page itself, which no FormFrame holds, tells its answer. */
type OnPage = {
	/** Shows beside the pressed button what did not work; undefined, at the next submit, takes it away. */
	tell: (told: Told | undefined) => void;
	/** What a save toasts: a text, or made from the action's data. */
	message?: string | ((data: Record<string, any>) => string);
	/** What Undo in that toast posts, made from the action's data. */
	undo?: (data: Record<string, any>) => Undo | undefined;
	/** A form page that the toast leads to, made from the action's data; it opens in its sheet. */
	next?: (data: Record<string, any>) => { label: string; href: string; title: string } | undefined;
	/** The page shows what is stored: it loads again after a save, and after no answer. */
	again?: boolean;
};

/** The submit function of a form of a page itself. A failure keeps the page and every value. */
export const savedOnPage = ({ tell, message = '', undo, next, again = false }: OnPage): SubmitFunction =>
	sent(({ formElement, action }) => {
		const sentence = deleted(action);
		const here = stillAt(formElement);
		const online = navigator.onLine;
		tell(undefined);
		return async ({ result, update }) => {
			// The entry's row, and an alert in it, leave with the list.
			if (isGone(result)) {
				toast.failure(goneBecause(result.error, sentence));
				loadAgain();
				return;
			}
			const failure = saveFailure(result, online);
			const isSaved = result.type === 'success' || (result.type === 'redirect' && !failure);
			const data = result.type === 'success' ? (result.data ?? {}) : {};
			const text = typeof message === 'string' ? message : message(data);
			// The toast waits for no load.
			const back = isSaved ? undo?.(data) : undefined;
			const to = isSaved ? next?.(data) : undefined;
			if (back) toastUndo(text, back);
			else if (to) toast(text, { action: { label: to.label, onClick: () => openSheet(to.href, to.title) } });
			else if (isSaved && text) toast(text);
			if (!(await here())) {
				// once's update says what did not work, and loads the page they are on now.
				await update();
				return;
			}
			if (failure) tell(failure);
			// The redirect of a page to itself: following it would put an error page in its place if the load failed.
			else if (!again || result.type !== 'redirect') await update({ reset: false, refreshAll: again ? false : undefined });
			if (again && (isSaved || failure?.outcome === 'no-answer')) loadAgain();
		};
	});
