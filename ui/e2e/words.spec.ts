import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { expect, test } from '@playwright/test';
import { addMedication, freshMember } from './glp-setup';

// DESIGN 9.6: apostrophes and quotation marks are typographic in every sentence a person reads.

const SRC = join(import.meta.dirname, '../src');
const STRAIGHT = /[A-Za-z]'[A-Za-z]|[a-z] "[A-Z][a-z]+ [a-z]+"/;

test('no sentence in the source has a straight apostrophe or quotation mark', () => {
	const files = readdirSync(SRC, { recursive: true, encoding: 'utf8' }).filter((f) => /\.(ts|svelte)$/.test(f));
	const found = files.flatMap((file) => {
		const text = readFileSync(join(SRC, file), 'utf8');
		// The kit words its own files.
		if (/tenantkit: generated|Code generated|@generated/.test(text.slice(0, 300))) return [];
		const spoken = text.replace(/\/\*[\s\S]*?\*\/|<!--[\s\S]*?-->|(^|\s)\/\/.*$/gm, '');
		return spoken.split('\n').flatMap((line) => (STRAIGHT.test(line) ? [`${file}: ${line.trim()}`] : []));
	});
	expect(files.length).toBeGreaterThan(50);
	expect(found).toEqual([]);
});

test('and none is on a page', async ({ browser, page }) => {
	await freshMember(browser, page);
	await addMedication(page, 'Mounjaro (tirzepatide, injection)');
	const paths = ['/', '/timeline', '/insights', '/medications', '/weight', '/level', '/side-effects', '/intake', '/sites'];
	for (const path of [...paths, '/export', '/recap', '/notifications', '/profile', '/profile/erase', '/doses/new']) {
		await page.goto(path);
		expect(await page.getByRole('main').innerText(), path).not.toMatch(/['"]/);
	}
});
