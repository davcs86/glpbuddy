import type { FormError } from '@hom3lab/tenant-kit-ui';

/** What a FormErrorSummary lists of a form's errors: each leads to its field, whose id is `{uid}-{key}`. */
export const summaryOf = (uid: string, errors: Record<string, string> = {}): FormError[] =>
	Object.entries(errors).map(([key, message]) => ({ field: `${uid}-${key}`, message }));
