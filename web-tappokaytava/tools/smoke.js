// Savutesti: avaa pelin puhelimen vaakanäkymässä, aloittaa, hyppää yöhön ja raportoi konsolivirheet.
// Käyttö: node tools/smoke.js   (vaatii Playwrightin ja Chromiumin)
const { chromium } = require('playwright');
const path = require('path');
const fs = require('fs');
(async () => {
  const root = path.resolve(__dirname, '..');
  const out = path.join(__dirname, 'out');
  fs.mkdirSync(out, { recursive: true });
  const b = await chromium.launch();
  const p = await b.newPage({ viewport: { width: 900, height: 420 }, hasTouch: true, isMobile: true });
  const errs = [];
  p.on('console', m => { if (m.type() === 'error') errs.push(m.text()); });
  p.on('pageerror', e => errs.push('PAGEERR ' + e.message));
  await p.goto('file://' + path.join(root, 'index.html'));
  await p.waitForTimeout(1200);
  await p.screenshot({ path: path.join(out, 'menu.png') });
  await p.click('#start');
  await p.waitForTimeout(1500);
  await p.screenshot({ path: path.join(out, 'day.png') });
  await p.tap('#skip');
  await p.waitForTimeout(6000);
  await p.screenshot({ path: path.join(out, 'night.png') });
  await b.close();
  console.log(errs.length ? 'virheitä: ' + JSON.stringify(errs.slice(0, 20)) : 'ok: ei konsolivirheitä');
  process.exit(errs.length ? 1 : 0);
})();
