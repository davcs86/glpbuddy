import { goto } from '$app/navigation';
import { SENTENCES } from '@hom3lab/tenant-kit-ui';

/** Saves the file at href without leaving the page. A refusal leads back to its page, as without JavaScript; `tell`
 * says beside `button` that the service or the connection failed. */
export async function download(href: string, button: HTMLElement | null, tell: (sentence: string) => void) {
	if (button?.ariaBusy === 'true') return;
	const online = navigator.onLine;
	tell('');
	if (button) button.ariaBusy = button.ariaDisabled = 'true';
	try {
		const answer = await fetch(href);
		const name = /filename="([^"]+)"/.exec(answer.headers.get('content-disposition') ?? '')?.[1];
		if (answer.ok && name) save(await answer.blob(), name);
		else if (answer.ok && answer.redirected) await goto(answer.url, { reset: false });
		else tell(SENTENCES.serverError);
	} catch {
		tell(online ? SENTENCES.serverError : SENTENCES.offline);
	} finally {
		if (button) button.ariaBusy = button.ariaDisabled = null;
	}
}

function save(file: Blob, name: string) {
	const link = document.createElement('a');
	link.href = URL.createObjectURL(file);
	link.download = name;
	link.click();
	// The browser reads the address after the click has returned.
	setTimeout(() => URL.revokeObjectURL(link.href), 60_000);
}

/** The submit handler of a GET form whose answer is a file. */
export const downloads = (tell: (sentence: string) => void) => (event: SubmitEvent) => {
	event.preventDefault();
	const form = event.currentTarget as HTMLFormElement;
	const asked = [...new FormData(form)].map(([name, value]) => [name, String(value)]);
	void download(`${form.action}?${new URLSearchParams(asked)}`, event.submitter, tell);
};
