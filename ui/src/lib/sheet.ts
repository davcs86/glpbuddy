import type { SubmitFunction } from '$app/forms';
import { goto, invalidateAll, preloadData } from '$app/navigation';
import { page } from '$app/state';
import { failedSave, toast } from '@hom3lab/tenant-kit-ui';

// The app's own record forms in a FormSheet over the page that links to them (the add-screen skill, step 4); the
// shell's sheet keeps the kit's forms, under its own page.state key.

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
	earlier = page.form;
	const record: OpenSheet = { href: a.pathname, title: a.dataset.drawer ?? '', data: result.data };
	await goto(href, { state: { record } as App.PageState, shallow: true });
}

/** The late-or-early question's title (the home page spec's row heading). */
export const QUESTION_TITLE = 'A question about a dose';

const QUESTION = /^\/doses\/[^/]+\/question$/;

/** Opens path in the sheet over the page, as a click on its link would. */
async function openInSheet(path: string, title: string) {
	const result = await preloadData(path);
	if (result.type !== 'loaded' || result.status !== 200) return goto(path);
	earlier = page.form;
	const record: OpenSheet = { href: path, title, data: result.data };
	await goto(path, { state: { record } as App.PageState, shallow: true });
}

const OFFLINE = "No connection, so this wasn't saved. Try again when you're back online.";
const SERVER_ERROR = "Something went wrong on our side and this wasn't saved. Try again in a moment.";

/** In the sheet, a save closes it, refreshes the page under it and toasts message; a refusal stays in the sheet; a
 * failure keeps the sheet and every value. As a page, SvelteKit applies the answer. */
export function savedInSheet(message: string): SubmitFunction {
	return () =>
		async ({ result, update }) => {
			if (result.type === 'error') {
				failedSave(!navigator.onLine ? OFFLINE : SERVER_ERROR);
				return;
			}
			if (!openSheet() || result.type === 'failure') {
				await update({ reset: false });
				return;
			}
			history.back();
			for (let i = 0; i < 100 && openSheet(); i++) await new Promise((r) => setTimeout(r, 20));
			await invalidateAll();
			toast.dismiss();
			toast(message);
			// A dose that asks the late-or-early question: the question opens next, over the refreshed page.
			if (result.type === 'redirect' && QUESTION.test(result.location))
				await openInSheet(result.location, QUESTION_TITLE);
		};
}
