// Test-only: what does the real UI show when loading preferences fails?
import { chromium } from '@playwright/test';
import { mkdirSync, writeFileSync } from 'node:fs';
const BASE = 'http://localhost:9081', PREFS = '/api/user/prefs';
mkdirSync('shots', { recursive: true });
const browser = await chromium.launch();
const results = [];
const isPrefs = (url) => url.pathname === PREFS;

const login = await browser.newContext({ baseURL: BASE });
{
  const page = await login.newPage();
  await page.goto('/provider');
  await page.getByLabel('Select Provider').click();
  await page.getByRole('menuitem', { name: 'Local' }).click();
  await page.waitForURL((u) => u.pathname === '/', { timeout: 60000 });
}
const storageState = await login.storageState();
const api = login.request;
const save = async (catalogContent) => {
  const r = await api.post(PREFS, { data: { usersExtensionPreferences: { catalogContent } } });
  if (!r.ok()) throw new Error(`saving the preference returned ${r.status()}`);
};
const saved = async () => (await (await api.get(PREFS)).json())?.usersExtensionPreferences?.catalogContent;

async function scenario(name, run) {
  const context = await browser.newContext({ baseURL: BASE, storageState, viewport: { width: 1440, height: 1000 } });
  // Records every state in which the Catalog card was in the DOM, however briefly.
  await context.addInitScript(() => {
    window.__card = [];
    const look = () => {
      const s = document.querySelector('[data-testid="catalog-section-heading"]')?.parentElement.querySelector('input[name="OperatorSwitch"]');
      const state = s ? `${s.disabled ? 'disabled' : 'enabled'}/${s.checked ? 'on' : 'off'}` : 'absent';
      if (window.__card.at(-1) !== state) window.__card.push(state);
    };
    new MutationObserver(look).observe(document, { subtree: true, childList: true, attributes: true });
  });
  const page = await context.newPage();
  const requests = [];
  page.on('response', (r) => { if (isPrefs(new URL(r.url()))) requests.push(`${r.request().method()} ${r.status()}`); });
  page.on('requestfailed', (r) => { if (isPrefs(new URL(r.url()))) requests.push(`${r.method()} failed`); });
  const out = { name };
  try { await run(page, out); } catch (e) { out.error = String(e).split('\n')[0]; }
  await page.waitForTimeout(3000);
  out.cardStates = await page.evaluate(() => window.__card);
  out.orgErrorPage = await page.getByText('Error occurred while fetching your current organization').count();
  out.requests = requests; out.savedAfter = await saved();
  await page.screenshot({ path: `shots/${name}.png` });
  results.push(out); console.log(JSON.stringify(out));
  await context.close();
}
const heading = (page) => page.getByTestId('catalog-section-heading');
const get = (handler) => (route) => (route.request().method() === 'GET' ? handler(route) : route.continue());

const fail = get((r) => r.fulfill({ status: 500, body: 'x' }));
const nav = (page) => page.getByTestId('extensions').or(page.getByRole('link', { name: 'Extensions' })).or(page.getByText('Extensions', { exact: true })).first();
// Client-side navigation through the menu, as in Meshery's own browser tests.
const open = async (page) => { await page.goto('/'); await nav(page).click({ timeout: 25000 }); await heading(page).waitFor({ timeout: 25000 }); };
const failing = async (page) => { await page.goto('/'); await page.waitForTimeout(10000); };

await save(false);
await Promise.all([
  scenario('control-saved-off', open),
  scenario('first-load-500', async (page) => { await page.route(isPrefs, fail); await failing(page); }),
  scenario('first-load-network-error', async (page) => { await page.route(isPrefs, get((r) => r.abort())); await failing(page); }),
  scenario('recovers-after-two-failures', async (page) => {
    let n = 0; await page.route(isPrefs, get((r) => (n++ < 2 ? r.fulfill({ status: 500, body: 'x' }) : r.continue()))); await open(page);
  }),
  scenario('response-without-setting', async (page) => {
    await page.route(isPrefs, get(async (r) => { const res = await r.fetch(); const j = await res.json(); delete j.usersExtensionPreferences; await r.fulfill({ response: res, json: j }); }));
    await open(page);
  }),
]);
// Changes the saved value, so it runs alone.
await scenario('refresh-fails-after-save', async (page, out) => {
  await open(page); await page.waitForTimeout(2000); await page.route(isPrefs, fail);
  await heading(page).locator('..').locator('input[name="OperatorSwitch"]').click(); await page.waitForTimeout(4000);
  out.cardAfterFailedRefresh = await heading(page).count();
  await page.screenshot({ path: 'shots/refresh-fails-after-save-page.png' });
});
writeFileSync('result.json', JSON.stringify(results, null, 1));
await browser.close();
if (results.some((x) => x.error) || results.find((x) => x.name === 'control-saved-off').cardStates.at(-1) !== 'enabled/off') { console.error('control failed: results are not usable'); process.exit(1); }
