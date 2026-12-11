'use strict';

const fs = require('fs');
const path = require('path');
const { JSDOM } = require('jsdom');

function createHud(fetchMock) {
  const file = path.join(__dirname, '..', 'overlay', 'sidekick-hud.html');
  const html = fs.readFileSync(file, 'utf8');
  const dom = new JSDOM(html, { runScripts: 'outside-only', url: 'http://127.0.0.1/overlay/sidekick/hud' });
  const { window } = dom;
  window.fetch = fetchMock;
  window.setInterval = () => 0;
  window.console.error = jest.fn();
  window.io = () => ({ on: jest.fn(), emit: jest.fn() });

  const scripts = [...window.document.querySelectorAll('script:not([src])')];
  const inlineScript = scripts[scripts.length - 1].textContent;
  window.eval(`${inlineScript}\nwindow.__hudTest = { fetchEvents };`);

  return {
    dom,
    message: () => window.document.getElementById('availability-message'),
    hooks: window.__hudTest
  };
}

describe('Sidekick HUD fetch availability', () => {
  test('reports event-feed failure instead of silently showing a stale feed, then clears on recovery', async () => {
    // The first call is the HUD's own initial load.
    const fetchMock = jest.fn()
      .mockResolvedValueOnce({ ok: true, json: async () => ({ success: true, events: [] }) })
      .mockRejectedValueOnce(new Error('synthetic network failure'))
      .mockResolvedValueOnce({ ok: false, status: 503, json: async () => ({}) })
      .mockResolvedValueOnce({ ok: true, json: async () => ({ success: true, events: [] }) });
    const hud = createHud(fetchMock);

    // Let the HUD's own initial load settle before driving refreshes.
    await new Promise(resolve => setTimeout(resolve, 0));

    // The HUD's initial load succeeded.
    expect(hud.message().classList.contains('hidden')).toBe(true);

    await hud.hooks.fetchEvents();
    // A rejected request must be reported, not silently rendered as an empty feed.
    expect(hud.message().textContent).toBe('Event feed unavailable');
    expect(hud.message().classList.contains('hidden')).toBe(false);

    await hud.hooks.fetchEvents();
    expect(hud.message().textContent).toBe('Event feed unavailable');
    expect(hud.message().classList.contains('hidden')).toBe(false);

    await hud.hooks.fetchEvents();
    // Recovery clears the notice again.
    expect(hud.message().textContent).toBe('');
    expect(hud.message().classList.contains('hidden')).toBe(true);
    hud.dom.window.close();
  });
});
