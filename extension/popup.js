// Works in Chrome, Edge, Brave, Opera (chrome.*) and Firefox (browser.*).
const B = globalThis.browser ?? globalThis.chrome;
const $ = id => document.getElementById(id);
const send = m => Promise.resolve(B.runtime.sendMessage(m)).catch(() => null);
const fmtSize = b => {
  if (!(b > 0)) return "";
  const u = ["B", "KB", "MB", "GB"];
  let i = 0;
  while (b >= 1024 && i < u.length - 1) { b /= 1024; i++; }
  return (i ? b.toFixed(b < 10 ? 1 : 0) : b) + " " + u[i];
};

const fmtDur = s => {
  s = Math.round(s);
  if (!(s > 0)) return "";
  const h = Math.floor(s / 3600), m = String(Math.floor((s % 3600) / 60)).padStart(h ? 2 : 1, "0"), x = String(s % 60).padStart(2, "0");
  return h ? `${h}:${m}:${x}` : `${m}:${x}`;
};

const useTheme = th => {
  if (th === "light" || th === "dark") document.documentElement.dataset.theme = th;
  else delete document.documentElement.dataset.theme;
  try { localStorage.setItem("zl.theme", th || ""); } catch {}
};
try { useTheme(localStorage.getItem("zl.theme")); } catch {}
const el = (tag, cls, text) => { const n = document.createElement(tag); if (cls) n.className = cls; if (text != null) n.textContent = text; return n; };

const metaOf = it => [it.live ? "Live" : fmtDur(it.duration), (it.quals || []).length > 1 ? `up to ${it.quals[0]}p` : (it.quals || []).length ? `${it.quals[0]}p` : "", fmtSize(it.size)].filter(Boolean).join(" · ");

(async () => {
  const [tab] = await B.tabs.query({ active: true, currentWindow: true });
  let host = "";
  try { host = new URL(tab?.url || "").hostname.toLowerCase(); } catch {}

  const p = await send({ type: "ping" }), up = !!(p && p.ok);
  showLink(p);
  $("open").disabled = $("opts").disabled = !up;
  $("open").onclick = async () => { if ((await send({ type: "show-app" }) || {}).ok) window.close(); };
  $("opts").onclick = async () => { if ((await send({ type: "show-app", page: "browser" }) || {}).ok) window.close(); };

  // Detected videos / streams on this tab
  const box = $("videos");
  const bl = host ? await send({ type: "is-blocked", host }) : null;
  const blocked = bl && bl.blocked;
  const r = tab && !blocked ? await send({ type: "media-list", tabId: tab.id }) : null;
  const items = (r && r.items) || [];
  $("vcount").textContent = items.length ? String(items.length) : "";
  if (blocked) box.replaceChildren(el("div", "empty", (bl.message || "VivaZipline doesn't download from this site") + "."));
  else if (!items.length) box.replaceChildren(el("div", "empty", "No media detected yet. Start playback, then reopen."));
  else {
    box.replaceChildren();
    for (const it of items) {
      const row = el("div", "row"), t = el("span", "t"), meta = el("span", "m", metaOf(it)), b = el("button", "sm", "Download");
      row.title = it.url;
      t.append(el("span", "n", it.title), meta);
      row.append(el("span", "tag", it.kind === "hls" ? "HLS" : it.kind === "dash" ? "DASH" : it.kind === "split" ? "Video" : it.kind === "audio" ? "Audio" : "File"), t, b);
      b.onclick = async () => {
        b.textContent = "…";
        const res = await send({ type: "send-media", tabId: tab.id, url: it.url, frameUrl: tab.url });
        b.textContent = res && res.ok ? "Sent ✓" : "Failed";
        b.className = "sm " + (res && res.ok ? "done" : "bad");
        meta.className = "m" + (res && res.ok ? "" : " bad");
        meta.textContent = res && res.ok ? metaOf(it) : (res && res.error) || "Couldn't reach VivaZipline";
        meta.hidden = !meta.textContent;
      };
      meta.hidden = !meta.textContent;
      box.appendChild(row);
    }
  }

  // Firefox optional host permission prompt when ungranted
  if (B.permissions && B.permissions.contains) {
    const all = { origins: ["<all_urls>"] };
    const ok = await B.permissions.contains(all).catch(() => true);
    $("perm").hidden = ok;
    $("grant").onclick = async () => { if (await B.permissions.request(all).catch(() => false)) $("perm").hidden = true; };
  }

  // Browser settings synced with VivaZipline Settings -> Browser
  const pr = (await send({ type: "prefs" })) || {};
  let s = pr.prefs || { enabled: true, autoStart: true, takeover: false, minKB: 256, videoButton: true, noButton: [] };
  if (pr.theme !== undefined) useTheme(pr.theme);
  const show = () => {
    const extOn = s.enabled !== false;
    const autoOn = s.autoStart !== false;
    $("exton").checked = extOn;
    $("autostart").checked = autoOn;
    $("takeover").checked = !!s.takeover;
    $("vbtn").checked = s.videoButton !== false;
    $("autostart").disabled = $("takeover").disabled = $("vbtn").disabled = !extOn;
    $("siteoff").hidden = !extOn || !(host && (s.noButton || []).includes(host));
    $("exthint").textContent = extOn
      ? "Extension is active."
      : "Disabled: browser downloads and opens links directly.";
    $("ashint").textContent = autoOn
      ? "“Download with VivaZipline” starts downloading immediately."
      : "“Download with VivaZipline” opens Add Link to confirm first.";
    $("tkhint").textContent = s.takeover
      ? `${s.minKB > 0 ? `Files ${fmtSize(s.minKB * 1024)}+` : "Downloads"} route to VivaZipline. Cancel Add Link to return to browser.`
      : "Off by default. Filters & minimum file size live in VivaZipline settings.";
  };
  show();
  const change = async c => {
    const r = await send({ type: "set-prefs", change: c });
    if (r && r.prefs) s = r.prefs;
    show();
    $("setmsg").textContent = r && r.sent ? "" : "Saved locally. Syncs when VivaZipline is running.";
  };
  $("exton").onchange = () => change({ enabled: $("exton").checked });
  $("autostart").onchange = () => change({ autoStart: $("autostart").checked });
  $("takeover").onchange = () => change({ takeover: $("takeover").checked });
  $("vbtn").onchange = () => change({ videoButton: $("vbtn").checked });
  $("siteon").onclick = () => change({ noButton: (s.noButton || []).filter(h => h !== host) });

  // Shortcuts
  const keys = B.commands && B.commands.getAll ? await B.commands.getAll().catch(() => []) : [];
  const said = { "zl-download": "Download hovered link or video", "_execute_action": "Open VivaZipline menu" };
  for (const c of keys.filter(c => said[c.name]).sort((a, b) => Object.keys(said).indexOf(a.name) - Object.keys(said).indexOf(b.name))) {
    $("keys").append(c.shortcut ? el("kbd", "", c.shortcut) : el("span", "unset", "Not set"), el("span", "", said[c.name]));
  }
  const shortcutsURL = /Edg\//.test(navigator.userAgent) ? "edge://extensions/shortcuts" : "chrome://extensions/shortcuts";
  const setKeys = B.commands && B.commands.openShortcutSettings ? () => B.commands.openShortcutSettings()
    : typeof B.runtime.getBrowserInfo !== "function" ? () => B.tabs.create({ url: shortcutsURL }) : null;
  if ($("keys").childElementCount && setKeys) {
    const a = el("a", "", "Change shortcuts");
    a.onclick = () => { setKeys(); window.close(); };
    $("keys").append(el("span"), a);
  }

  // Add link manually (HTTP/HTTPS/FTP/Magnet)
  const add = async () => {
    const url = $("url").value.trim();
    if (!/^(https?|ftps?|magnet):/i.test(url)) { $("msg").textContent = "Enter an http, https, ftp or magnet link"; return; }
    const res = await send({ type: "send", url, referer: tab?.url || "", title: tab?.title || "", tabId: tab?.id });
    $("msg").textContent = res && res.ok ? "Sent to VivaZipline ✓" : (res && res.error) || "Couldn't reach VivaZipline";
    if (res && res.ok) $("url").value = "";
  };
  $("go").onclick = add;
  $("url").addEventListener("keydown", e => { if (e.key === "Enter") add(); });
})();
