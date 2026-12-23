import type { SubmitFunction } from '$app/forms';
import { goto, preloadData, refreshAll } from '$app/navigation';
import { navigating, page } from '$app/state';
import { failedSave, toast } from '@hom3lab/tenant-kit-ui';
import { tick } from 'svelte';

// The app's own record forms in a FormSheet over the page that links to them (the add-screen skill, step 4), and the
// answers of every form; the shell's sheet keeps the kit's forms, under its own page.state key.

/** The open sheet: the form page's path, the sheet's title, the page's loaded data and the answer before it opened. */
export type OpenSheet = { href: string; title: string; data: Record<string, unknown> };

export const openSheet = (): OpenSheet | undefined =>
	(page.state as { record?: OpenSheet } | undefined)?.record;

/** page.form when the sheet opened: the sheet's page starts without that older answer. */
let earlier: unknown = null;
export const answerFor = (form: unknown) => (form === earlier ? null : form);

/** A plain click on a data-drawer link opens its page in the sheet; any other click follows the link. */
export async function inSheet(e: MouseEvent) {
	if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
	const a = e.currentTarget as HTMLAnchorElement;
	e.preventDefault();
	const href = a.pathname + a.search;
	const result = await preloadData(href);
	if (result.type !== 'loaded' || result.status !== 200) return goto(href);
	await show(href, { href: a.pathname, title: a.dataset.drawer ?? '', data: result.data });
}

async function show(url: string, record: OpenSheet) {
	earlier = page.form;
	stale ||= refreshing > 0;
	await goto(url, { state: { record } as App.PageState, shallow: true });
}

/** The late-or-early question's title (the home page spec's row heading). */
export const QUESTION_TITLE = 'A question about a dose';

const QUESTION = /^\/doses\/[^/]+\/question$/;

/** Opens the question at path over the page at under, as a click on its link would, unless the person has opened a
 * sheet or gone on by then: it stays on Home. */
async function ask(path: string, under: string) {
	const free = () => !openSheet() && navigating.to === null && location.pathname === under;
	if (!free()) return;
	const result = await preloadData(path);
	if (!free()) return;
	if (result.type !== 'loaded' || result.status !== 200) return goto(path);
	await show(path, { href: path, title: QUESTION_TITLE, data: result.data });
}

const OFFLINE = "No connection, so this wasn’t saved. Try again when you’re back online.";
const SERVER_ERROR = "Something went wrong on our side and this wasn’t saved. Try again in a moment.";

/** Set while the page under the sheet shows what is no longer so: it is loaded again when the sheet closes. */
let stale = false;
/** The loads of this page that run now; a sheet that opens cancels them. */
let refreshing = 0;
async function whileRefreshing(work: Promise<unknown>) {
	refreshing++;
	await work.finally(() => refreshing--);
}

/** Loads the page again; under an open sheet once that has closed, since it would lose the sheet's last answer. */
export async function refresh() {
	stale = openSheet() !== undefined;
	if (!stale) await whileRefreshing(refreshAll());
}
export function refreshStale() {
	if (stale) void refresh();
}

/** The app's one toast (PATTERNS P3): the one before it goes first. */
export function say(message: string) {
	toast.dismiss();
	toast(message);
}

type Answer = Parameters<Exclude<Awaited<ReturnType<SubmitFunction>>, void>>[0];
type Control = HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement;

const isSaved = ({ result }: Answer) => result.type === 'success' || result.type === 'redirect';

/** Why nothing was saved: the refusal's first message, or the fixed sentence of a failure. */
function reason({ result }: Answer): string {
	if (result.type !== 'failure') return navigator.onLine ? SERVER_ERROR : OFFLINE;
	const { errors, maintenance, message, error, restore } = (result.data ?? {}) as Record<string, any>;
	return String(Object.values(errors ?? maintenance?.errors ?? {})[0] ?? message ?? error ?? restore ?? '');
}

type Given = Map<Control, { form: HTMLFormElement | null; value: string; checked?: boolean; unit?: string }>;

/** The unit a typed number stands in: the form's hidden "goal_shown" beside "goal", "goal_st" or "goal_lb". */
function unitOf({ form, name, type }: Control) {
	if (type !== 'text') return undefined;
	const shown = form?.querySelectorAll<HTMLInputElement>('input[type=hidden][name$=_shown]') ?? [];
	return [...shown].find((s) => name.startsWith(s.name.replace(/_shown$/, '')))?.value;
}

/** Notes what a control holds, as the last one the person changed. */
function note(given: Given, control: Control) {
	given.delete(control);
	const checked = 'checked' in control ? control.checked : undefined;
	given.set(control, { form: control.form, value: control.value, checked, unit: unitOf(control) });
}

/** Gives every control back what the person gave it, in their order: a choice may set the fields after it, or draw
 * them anew, so each is let through before the next. */
async function giveBack(given: Given) {
	for (const [noted, { form, value, checked, unit }] of given) {
		const same = (c: Control) =>
			c.name === noted.name && c.type === noted.type && (checked === undefined || c.value === value);
		const control = noted.isConnected ? noted : ([...(form?.elements ?? [])] as Control[]).find(same);
		// A number typed in another unit than its field has now would be misread.
		if (!control || unitOf(control) !== unit) continue;
		control.value = value;
		if (checked !== undefined) (control as HTMLInputElement).checked = checked;
		// Text is kept on input, a radio's or a checkbox's state on change.
		for (const type of ['input', 'change']) control.dispatchEvent(new Event(type, { bubbles: true }));
		await tick();
	}
}

/** What was typed or chosen in the page's forms before its script ran. Read before Svelte hydrates them, which drops
 * a choice; the function returned gives it back once they listen. */
export function givenEarly(): () => Promise<void> {
	const given: Given = new Map();
	for (const control of document.querySelectorAll<Control>('form[method=post i] :is(input, select, textarea)'))
		if (isChanged(control)) note(given, control);
	return () => giveBack(given);
}

function isChanged(control: Control): boolean {
	if (control instanceof HTMLSelectElement) return [...control.options].some((o) => o.defaultSelected && !o.selected);
	if (control instanceof HTMLInputElement && control.type === 'radio') return control.checked && !control.defaultChecked;
	if (control instanceof HTMLInputElement && control.type === 'checkbox') return control.checked !== control.defaultChecked;
	return control.value !== control.defaultValue;
}

/** Called at a submit. `left` is true once the person has gone to another page or closed the sheet; `apply` applies the
 * answer, keeps the focus on a page that redirects to itself and gives back what was typed while the save ran. */
function submitted(form: HTMLFormElement) {
	const path = location.pathname;
	const sheet = openSheet();
	const given: Given = new Map();
	const heard = ({ target }: Event) => note(given, target as Control);
	form.addEventListener('input', heard);
	return {
		left: () => navigating.to !== null || location.pathname !== path || openSheet() !== sheet,
		apply: async (answer: Answer) => {
			const { result } = answer;
			if (result.type === 'redirect' && new URL(result.location, location.href).pathname === path)
				await whileRefreshing(goto(result.location, { refreshAll: true, reset: false }));
			else await whileRefreshing(answer.update({ reset: false }));
			form.removeEventListener('input', heard);
			await giveBack(given);
		}
	};
}

/** The answer to a form its person has left: it moves nobody. A save refreshes where they are now, and either way a
 * toast says what became of it. */
async function late(answer: Answer, message: string) {
	if (!isSaved(answer)) {
		say(`Couldn’t save. ${reason(answer)}`.trimEnd());
		if (answer.result.status === 409) await refresh();
		return;
	}
	await navigating.complete?.catch(() => {});
	await refresh();
	if (message) say(message);
}

/** The submit function of a form that stays on its page: the answer is applied there, and a save toasts message; with
 * none the page says it itself. */
export function savedInPage(message: string | ((data: Record<string, unknown>) => unknown) = ''): SubmitFunction {
	return ({ formElement }) => {
		const { left, apply } = submitted(formElement);
		return async (answer) => {
			const { result } = answer;
			const text =
				typeof message === 'string' ? message : String((result.type === 'success' && message(result.data ?? {})) || '');
			if (left()) return late(answer, text);
			await apply(answer);
			if (isSaved(answer) && text) say(text);
		};
	};
}

/** In the sheet, a save closes it, refreshes the page under it and toasts message; a refusal stays in the sheet; a
 * failure keeps the sheet and every value. As a page, SvelteKit applies the answer. */
export function savedInSheet(message: string): SubmitFunction {
	return ({ formElement }) => {
		const { left, apply } = submitted(formElement);
		return async (answer) => {
			const { result } = answer;
			if (left()) return late(answer, message);
			if (result.type === 'error') {
				failedSave(reason(answer));
				return;
			}
			if (!openSheet() || result.type === 'failure') {
				if (result.type === 'failure' && result.status === 409) stale = true;
				await apply(answer);
				return;
			}
			history.back();
			for (let i = 0; i < 100 && openSheet(); i++) await new Promise((r) => setTimeout(r, 20));
			const under = location.pathname;
			await refresh();
			say(message);
			// A dose that asks the late-or-early question: the question opens next, over the refreshed page.
			if (result.type === 'redirect' && QUESTION.test(result.location)) await ask(result.location, under);
		};
	};
}
