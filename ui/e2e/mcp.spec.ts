import { join } from 'node:path';
import { DatabaseSync } from 'node:sqlite';
import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { addMedication, freshMember, hydrated } from './glp-setup';

/** Leaves a row the way the MCP listener would: the kit's harness cannot write through MCP. */
function markAddedThroughMcp(table: 'doses' | 'weights' | 'side_effects' | 'intakes', id: string) {
	const dir = process.env.DATA_DIR;
	if (!dir) throw new Error('DATA_DIR is unset: run through scripts/ui-e2e.sh (pnpm test:e2e)');
	const db = new DatabaseSync(join(dir, 'glpbuddy.db'));
	try {
		db.exec('PRAGMA busy_timeout = 5000');
		db.prepare(`UPDATE ${table} SET source = 'mcp' WHERE id = ?`).run(id);
	} finally {
		db.close();
	}
}

async function axeClean(page: Page) {
	for (const width of [390, 1280]) {
		await page.setViewportSize({ width, height: 844 });
		expect((await new AxeBuilder({ page }).analyze()).violations, `axe at ${width} px`).toEqual([]);
	}
}

/** A member with a dose, a weight, a side effect and an intake, on the timeline; returns the four ids. */
async function populated(browser: Parameters<typeof freshMember>[0], page: Page) {
	await freshMember(browser, page);
	await addMedication(page, 'Ozempic (semaglutide, injection)', '0.25 mg');
	await hydrated(page, '/doses/new');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/timeline');
	await hydrated(page, '/weight/new');
	await page.getByLabel('Weight (kg)').fill('80');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/weight');
	await hydrated(page, '/side-effects/new');
	await page.getByRole('checkbox', { name: 'Nausea', exact: true }).check();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page).toHaveURL('/side-effects');
	await page.goto('/intake');
	await page.getByRole('link', { name: 'Add protein' }).click();
	const sheet = page.getByRole('dialog', { name: 'Add protein' });
	await sheet.getByLabel('Amount (g)').fill('30');
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet).toBeHidden();
	await hydrated(page, '/timeline');
	const id = async (name: RegExp) =>
		((await page.getByRole('link', { name }).getAttribute('href')) ?? '').split('/').pop() ?? '';
	return {
		dose: await id(/^\d\d:\d\d Dose · /),
		weight: await id(/^\d\d:\d\d Weight · /),
		effect: await id(/^\d\d:\d\d Side effect · /),
		intake: await id(/^\d\d:\d\d Protein · /)
	};
}

test('an entry added through MCP says so on the timeline', async ({ browser, page }) => {
	const ids = await populated(browser, page);
	markAddedThroughMcp('weights', ids.weight);
	markAddedThroughMcp('side_effects', ids.effect);
	await page.goto('/timeline');
	await expect(page.getByRole('link', { name: /Weight · .+ · added through MCP$/ })).toBeVisible();
	await expect(page.getByRole('link', { name: /^\d\d:\d\d Side effect · .+ · added through MCP$/ })).toBeVisible();
	await expect(page.getByRole('link', { name: /^\d\d:\d\d Dose · / })).not.toContainText('added through MCP');
	await expect(page.getByRole('link', { name: /^\d\d:\d\d Protein · / })).not.toContainText('added through MCP');

	markAddedThroughMcp('doses', ids.dose);
	markAddedThroughMcp('intakes', ids.intake);
	await page.goto('/timeline');
	await expect(page.getByRole('link', { name: /^\d\d:\d\d Dose · .+ · added through MCP$/ })).toBeVisible();
	await expect(page.getByRole('link', { name: /^\d\d:\d\d Protein · .+ · added through MCP$/ })).toBeVisible();
});

test('the marked timeline passes axe', async ({ browser, page }) => {
	const ids = await populated(browser, page);
	markAddedThroughMcp('weights', ids.weight);
	markAddedThroughMcp('doses', ids.dose);
	await hydrated(page, '/timeline');
	await expect(page.getByText('added through MCP').first()).toBeVisible();
	await axeClean(page);
});
