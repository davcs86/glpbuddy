import { tick } from 'svelte';

type Control = HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement;

function isChanged(control: Control): boolean {
	if (control instanceof HTMLSelectElement) return [...control.options].some((o) => o.defaultSelected && !o.selected);
	if (control instanceof HTMLInputElement && control.type === 'radio') return control.checked && !control.defaultChecked;
	if (control instanceof HTMLInputElement && control.type === 'checkbox') return control.checked !== control.defaultChecked;
	return control.value !== control.defaultValue;
}

/** What was typed, chosen or marked in the page's forms before its script ran. Read before Svelte hydrates them, which
 * drops a choice and a mark; the function returned gives it back once they listen. */
export function givenEarly(): () => Promise<void> {
	const given = [...document.querySelectorAll<Control>('form :is(input, select, textarea)')]
		.filter(isChanged)
		.map((control) => {
			const { form, value } = control;
			return { control, form, value, checked: 'checked' in control ? control.checked : undefined };
		});
	const field = document.activeElement;
	const { selectionStart: from = null, selectionEnd: to = null } =
		field instanceof HTMLInputElement || field instanceof HTMLTextAreaElement ? field : {};
	return async () => {
		// A choice may set the fields after it, or draw them anew, so each is let through before the next.
		for (const { control: noted, form, value, checked } of given) {
			const same = (c: Control) =>
				c.name === noted.name && c.type === noted.type && (checked === undefined || c.value === value);
			const control = noted.isConnected ? noted : ([...(form?.elements ?? [])] as Control[]).find(same);
			if (!control) continue;
			control.value = value;
			if (checked !== undefined) (control as HTMLInputElement).checked = checked;
			// Text is kept on input, a radio's or a checkbox's state on change.
			for (const type of ['input', 'change']) control.dispatchEvent(new Event(type, { bubbles: true }));
			await tick();
		}
		// Svelte sets the values again after this mount.
		await tick();
		if (from !== to && field === document.activeElement) (field as HTMLInputElement).setSelectionRange(from, to);
	};
}
