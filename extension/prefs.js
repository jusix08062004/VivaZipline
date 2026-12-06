// VivaZipline extension settings and keyboard shortcuts.
// Synced with the desktop app (Settings -> Browser) on each ping.

let prefsChain = Promise.resolve();
const prefsDo = f => (prefsChain = prefsChain.then(f).catch(() => {}));

// syncPrefs pushes pending offline popup changes first, then mirrors desktop settings locally.
function syncPrefs() {
  return prefsDo(async () => {
    const s = await B.storage.local.get({ prefs: null, prefsDirty: false });
    if (s.prefsDirty && s.prefs) {
      const r = await call("settings", s.prefs, 5000);
      if (r && r.ok && r.browser) await B.storage.local.set({ prefs: r.browser, prefsDirty: false });
      return;
    }
    const app = appCfg && appCfg.browser;
    if (app && JSON.stringify(app) !== JSON.stringify(s.prefs)) await B.storage.local.set({ prefs: app });
  });
}

// setPrefs updates local prefs immediately and sends the delta to VivaZipline when connected.
async function setPrefs(change) {
  return prefsDo(async () => {
    const cur = { ...DEFAULTS, ...((await B.storage.local.get({ prefs: null })).prefs || {}), ...change };
    await B.storage.local.set({ prefs: cur });
    if (typeof listenTakeover === "function") listenTakeover();
    if (typeof syncMenus === "function") syncMenus();
    const r = await call("settings", change, 5000);
    const sent = !!(r && r.ok && r.browser);
    await B.storage.local.set(sent ? { prefs: r.browser, prefsDirty: false } : { prefsDirty: true });
    return { ok: true, sent, prefs: sent ? r.browser : cur };
  });
}

// ---- Popup and video overlay messages
B.runtime.onMessage.addListener((msg, _sender, reply) => {
  switch (msg && msg.type) {
    case "prefs":
      settings().then(prefs => reply({ prefs, theme: (appCfg && appCfg.theme) || "" }));
      return true;
    case "set-prefs":
      setPrefs(msg.change || {}).then(reply);
      return true;
    case "hide-button":
      (async () => {
        const host = String(msg.host || "").toLowerCase();
        const s = await settings();
        reply(host && !s.noButton.includes(host) ? await setPrefs({ noButton: [...s.noButton, host] }) : { ok: true });
      })();
      return true;
    case "show-app":
      call("show", { page: msg.page || "" }, 3000, { start: true }).then(r => reply({ ok: !!r }));
      return true;
  }
});

// ---- Keyboard shortcut (Alt+Shift+Z): hovered link first, else active video on the page
B.commands && B.commands.onCommand.addListener((name, tab) => {
  if (name === "zl-download") hotkeyDownload(tab);
});

async function hotkeyDownload(tab) {
  if ((await settings()).enabled === false) return;
  if (!tab) [tab] = await B.tabs.query({ active: true, currentWindow: true });
  if (!tab || !/^https?:/i.test(tab.url || "")) return notifyBadge("off");
  let pageData = null;
  try {
    pageData = await B.tabs.sendMessage(tab.id, { type: "zl-read-page" }, { frameId: 0 });
  } catch {}
  const link = pageData && pageData.hover;
  if (link && link.url) {
    if (!(await pingNow()) || !(await send(link.url, link.page || tab.url, "", tab.title || "", await ctxOfTab(tab)))) notifyBadge("off");
    return;
  }
  const src = (pageData && pageData.videoSrc) || "";
  const items = await mediaList(tab.id, src).catch(() => []);
  const r = items.length ? await sendMedia(tab.id, items[0].url, tab.url) : null;
  if (!r || !r.ok) notifyBadge("off");
}
