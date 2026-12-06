import { Download, FolderOpen, Globe, Pause, Play, Plus, Search, Settings, ShieldCheck, Smartphone, Wifi } from "lucide-react";

const VERSION = "0.4.16";

export function DesktopWorkspaceFrame({
  dark = false,
  lang = "en",
  mode = "list",
}: {
  dark?: boolean;
  lang?: "en" | "ru";
  mode?: "list" | "inspector" | "torrents";
}) {
  const bg = dark ? "#141414" : "#ffffff";
  const chrome = dark ? "#1c1c1c" : "#f5f6f8";
  const card = dark ? "#1f1f1f" : "#ffffff";
  const muted = dark ? "#27272a" : "#f1f5f9";
  const border = dark ? "#303036" : "#e2e8f0";
  const fg = dark ? "#f4f4f5" : "#0f172a";
  const sub = dark ? "#a1a1aa" : "#64748b";
  const primary = dark ? "#3fd98e" : "#0a8f6b";
  const primaryFg = dark ? "#04281d" : "#ffffff";
  const selection = dark ? "rgba(63,217,142,0.16)" : "rgba(10,143,107,0.12)";

  const ru = lang === "ru";

  const cats = ru
    ? [
        { label: "Все", count: 5, active: mode !== "torrents" },
        { label: "Активные", count: 2, active: false },
        { label: "Готовые", count: 2, active: false },
        { label: "Очереди", count: 1, active: false },
        { label: "Торренты", count: 2, active: mode === "torrents" },
        { label: "Видео", count: 1, active: false },
      ]
    : [
        { label: "All", count: 5, active: mode !== "torrents" },
        { label: "Active", count: 2, active: false },
        { label: "Completed", count: 2, active: false },
        { label: "Queues", count: 1, active: false },
        { label: "Torrents", count: 2, active: mode === "torrents" },
        { label: "Video", count: 1, active: false },
      ];

  const rows =
    mode === "torrents"
      ? [
          {
            name: "archlinux-2026.12.01-x86_64.iso.torrent",
            kind: "TORRENT • uTP",
            pct: 76.4,
            meta: "901.5 MB / 1.18 GB • 24.8 MB/s • 18 seeds • 42 peers",
            done: false,
          },
          {
            name: "debian-12.8.0-amd64-DVD-1.iso",
            kind: "MAGNET • DHT",
            pct: 100,
            meta: "3.70 GB / 3.70 GB • Done • Ratio 1.42",
            done: true,
          },
        ]
      : [
          {
            name: "ubuntu-24.04.1-desktop-amd64.iso",
            kind: "HTTP • 16 THR",
            pct: 68.4,
            meta: "3.99 GB / 5.84 GB • 46.2 MB/s • ETA 00:41",
            done: false,
          },
          {
            name: `VivaZipline-${VERSION}-android-arm64-v8a.apk`,
            kind: "HTTP • SHA-256",
            pct: 100,
            meta: "20.9 MB / 20.9 MB • Verified • Done",
            done: true,
          },
          {
            name: "conference-keynote-4k.m3u8",
            kind: "HLS • MUXED",
            pct: 44.1,
            meta: "820 MB / 1.86 GB • 12 streams • 28.4 MB/s",
            done: false,
          },
        ];

  return (
    <div
      className="flex h-full w-full select-none flex-col overflow-hidden text-left"
      style={{ backgroundColor: bg, color: fg }}
    >
      {/* Titlebar */}
      <div
        className="flex items-center justify-between gap-2 border-b px-3 py-2"
        style={{ backgroundColor: chrome, borderColor: border }}
      >
        <div className="flex items-center gap-2">
          <div className="flex items-center gap-1.5">
            <span className="h-2.5 w-2.5 rounded-full bg-rose-500/80" />
            <span className="h-2.5 w-2.5 rounded-full bg-amber-400/80" />
            <span className="h-2.5 w-2.5 rounded-full bg-emerald-500/80" />
          </div>
          <img src="./logo.svg" alt="" className="ml-2 h-4 w-4" />
          <span className="text-[11px] font-bold">VivaZipline</span>
          <span
            className="inline-flex items-center gap-1 rounded px-2 py-0.5 text-[10px] font-semibold"
            style={{ backgroundColor: primary, color: primaryFg }}
          >
            <Plus className="h-2.5 w-2.5" />
            {ru ? "Добавить" : "Add URL"}
          </span>
        </div>

        <div
          className="hidden items-center gap-1.5 rounded-md border px-2 py-1 sm:flex"
          style={{ backgroundColor: bg, borderColor: border }}
        >
          <Search className="h-3 w-3 opacity-50" />
          <span className="text-[10px] opacity-60">
            {ru ? "Поиск загрузок и URL..." : "Filter downloads or URL..."}
          </span>
        </div>

        <div className="flex items-center gap-1.5">
          <span
            className="rounded px-1.5 py-0.5 font-mono text-[10px] font-semibold"
            style={{ backgroundColor: selection, color: primary }}
          >
            74.6 MB/s
          </span>
          <span
            className="flex h-6 w-6 items-center justify-center rounded-md border text-[10px]"
            style={{ backgroundColor: bg, borderColor: border }}
          >
            {dark ? "☀" : "🌙"}
          </span>
        </div>
      </div>

      {/* Body */}
      <div className="grid min-h-0 flex-1 grid-cols-[148px_1fr] sm:grid-cols-[176px_1fr]">
        {/* Sidebar */}
        <div
          className="flex flex-col justify-between border-r p-2.5"
          style={{ backgroundColor: chrome, borderColor: border }}
        >
          <div className="space-y-1">
            <div className="px-2 pb-1 text-[9px] font-bold uppercase tracking-wider" style={{ color: sub }}>
              {ru ? "Категории" : "Categories"}
            </div>
            {cats.map((c) => (
              <div
                key={c.label}
                className="flex items-center justify-between rounded-md px-2 py-1 text-[10.5px] font-medium"
                style={c.active ? { backgroundColor: selection, color: primary } : { color: fg }}
              >
                <span className="truncate">{c.label}</span>
                <span
                  className="rounded-full px-1.5 py-0.5 font-mono text-[9px]"
                  style={{
                    backgroundColor: c.active ? primary : muted,
                    color: c.active ? primaryFg : sub,
                  }}
                >
                  {c.count}
                </span>
              </div>
            ))}
          </div>

          <div className="space-y-1.5 pt-2">
            <div
              className="flex items-center gap-1.5 rounded-md border px-2 py-1.5 text-[9.5px]"
              style={{ backgroundColor: bg, borderColor: border }}
            >
              <span className="h-2 w-2 shrink-0 rounded-full" style={{ backgroundColor: primary }} />
              <span className="truncate font-medium">
                {ru ? "Браузер: Подключен" : "Browser: Connected"}
              </span>
            </div>
            <div className="flex gap-1">
              <div
                className="flex flex-1 items-center justify-center gap-1 rounded border py-1 text-[9.5px]"
                style={{ borderColor: border, color: sub }}
              >
                <Settings className="h-2.5 w-2.5" />
                {ru ? "Настройки" : "Settings"}
              </div>
            </div>
          </div>
        </div>

        {/* Main Workspace + Inspector */}
        <div className="flex min-h-0 flex-col justify-between p-3">
          <div className="space-y-2">
            {rows.map((r, idx) => (
              <div
                key={r.name}
                className="rounded-lg border p-2.5"
                style={{
                  backgroundColor: idx === 0 ? selection : card,
                  borderColor: idx === 0 ? primary : border,
                }}
              >
                <div className="flex items-center justify-between gap-2">
                  <div className="flex min-w-0 items-center gap-2">
                    <span
                      className="shrink-0 rounded px-1.5 py-0.5 font-mono text-[8.5px] font-bold"
                      style={{ backgroundColor: muted, color: primary }}
                    >
                      {r.kind}
                    </span>
                    <span className="truncate text-[11px] font-semibold">{r.name}</span>
                  </div>
                  <div className="flex shrink-0 items-center gap-1.5">
                    <span className="font-mono text-[10px] font-bold" style={{ color: primary }}>
                      {r.pct.toFixed(1)}%
                    </span>
                    <span
                      className="flex h-5 w-5 items-center justify-center rounded border"
                      style={{ borderColor: border, backgroundColor: bg }}
                    >
                      {r.done ? <FolderOpen className="h-2.5 w-2.5" /> : idx === 0 ? <Pause className="h-2.5 w-2.5" /> : <Play className="h-2.5 w-2.5" />}
                    </span>
                  </div>
                </div>
                <div className="mt-1.5 h-1.5 w-full overflow-hidden rounded-full" style={{ backgroundColor: muted }}>
                  <div className="h-full rounded-full" style={{ width: `${r.pct}%`, backgroundColor: primary }} />
                </div>
                <div className="mt-1 font-mono text-[9.5px]" style={{ color: sub }}>
                  {r.meta}
                </div>
              </div>
            ))}
          </div>

          {/* Bottom Inspector */}
          <div className="mt-2 rounded-lg border p-2.5" style={{ backgroundColor: chrome, borderColor: border }}>
            <div className="mb-2 flex items-center justify-between text-[10px]">
              <div className="flex gap-3 font-semibold">
                <span style={{ color: primary }}>{mode === "inspector" ? (ru ? "График скорости" : "Speed Chart") : ru ? "Сегменты (16)" : "Segments (16)"}</span>
                <span style={{ color: sub }}>{ru ? "Логи TLS/HTTP" : "Connection Logs"}</span>
              </div>
              <span className="font-mono text-[9.5px]" style={{ color: sub }}>
                46.2 MB/s avg
              </span>
            </div>

            {mode === "inspector" ? (
              <svg viewBox="0 0 400 58" className="h-14 w-full">
                <defs>
                  <linearGradient id="inspFill" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="0%" stopColor={primary} stopOpacity="0.35" />
                    <stop offset="100%" stopColor={primary} stopOpacity="0.02" />
                  </linearGradient>
                </defs>
                <path
                  d="M0,58 L0,42 L40,34 L80,38 L120,22 L160,26 L200,15 L240,18 L280,10 L320,14 L360,8 L400,11 L400,58 Z"
                  fill="url(#inspFill)"
                />
                <polyline
                  fill="none"
                  stroke={primary}
                  strokeWidth="2"
                  points="0,42 40,34 80,38 120,22 160,26 200,15 240,18 280,10 320,14 360,8 400,11"
                />
              </svg>
            ) : (
              <div className="grid grid-cols-8 gap-1">
                {[100, 100, 88, 72, 100, 64, 48, 92, 100, 56, 38, 79, 95, 42, 61, 24].map((p, idx) => (
                  <div key={idx} className="h-3 overflow-hidden rounded-sm" style={{ backgroundColor: muted }}>
                    <div className="h-full" style={{ width: `${p}%`, backgroundColor: p === 100 ? primary : `${primary}aa` }} />
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}

export function AndroidAndExtensionsFrame({ lang = "en" }: { lang?: "en" | "ru" }) {
  const ru = lang === "ru";
  return (
    <div
      className="grid h-full w-full select-none grid-cols-1 gap-4 p-4 sm:grid-cols-[1.1fr_0.9fr]"
      style={{ background: "linear-gradient(135deg, #0c1715 0%, #091118 55%, #111827 100%)", color: "#f8fafc" }}
    >
      {/* Left: Browser Extension Bridge & Guide Card */}
      <div className="flex flex-col justify-between rounded-xl border border-white/10 bg-white/5 p-3.5 backdrop-blur">
        <div className="space-y-2.5">
          <div className="flex items-center justify-between">
            <span className="inline-flex items-center gap-1.5 text-xs font-semibold text-emerald-300">
              <Globe className="h-3.5 w-3.5" />
              {ru ? "Мост браузеров (MV3 / Firefox)" : "Browser Extensions (MV3 / Firefox)"}
            </span>
            <span className="rounded-full bg-emerald-500/20 px-2 py-0.5 font-mono text-[9.5px] text-emerald-300">
              Native Messaging
            </span>
          </div>

          <div className="space-y-2 text-[10.5px]">
            {[
              { n: "1", t: ru ? "Chrome / Edge / Firefox передают URL + Cookie + Referer" : "Chrome, Edge & Firefox forward URL + Cookie + Referer" },
              { n: "2", t: ru ? "Опция мгновенного автостарта загрузки" : "Optional instant download auto-start toggle" },
              { n: "3", t: ru ? "Перехват .torrent, magnet: и видеопотоков HLS" : "Automatic .torrent, magnet: and HLS stream capture" },
            ].map((s) => (
              <div key={s.n} className="flex items-start gap-2 rounded-lg border border-white/10 bg-black/25 p-2">
                <span className="flex h-4 w-4 shrink-0 items-center justify-center rounded-full bg-emerald-400 text-[9.5px] font-bold text-emerald-950">
                  {s.n}
                </span>
                <span className="text-slate-200">{s.t}</span>
              </div>
            ))}
          </div>
        </div>

        <div className="mt-2 flex items-center justify-between rounded-lg border border-emerald-400/25 bg-emerald-500/10 px-2.5 py-1.5 text-[10px]">
          <span className="inline-flex items-center gap-1.5 text-emerald-200">
            <ShieldCheck className="h-3.5 w-3.5" />
            {ru ? "Очистка Zone.Identifier (MOTW)" : "Automatic MOTW cleanup"}
          </span>
          <span className="font-mono text-emerald-300">SHA-256</span>
        </div>
      </div>

      {/* Right: Android Liquid Glass Phone Preview */}
      <div className="flex items-center justify-center">
        <div className="flex h-full max-h-[300px] w-full max-w-[230px] flex-col justify-between rounded-2xl border border-white/20 bg-gradient-to-b from-white/15 to-white/5 p-3 shadow-2xl backdrop-blur-xl">
          <div className="flex items-center justify-between rounded-xl border border-white/15 bg-white/10 px-2.5 py-1.5">
            <div className="flex items-center gap-1.5">
              <img src="./logo.svg" alt="" className="h-4 w-4" />
              <span className="text-[11px] font-bold">VivaZipline</span>
            </div>
            <span className="rounded-full bg-emerald-400/20 px-2 py-0.5 font-mono text-[9px] text-emerald-300">
              Android
            </span>
          </div>

          <div className="space-y-2 py-2">
            <div className="rounded-xl border border-white/15 bg-white/10 p-2.5">
              <div className="flex items-center justify-between text-[10px]">
                <span className="font-semibold">release-arm64.apk</span>
                <span className="font-mono text-emerald-300">84%</span>
              </div>
              <div className="mt-1.5 h-1.5 overflow-hidden rounded-full bg-white/15">
                <div className="h-full w-[84%] rounded-full bg-emerald-400" />
              </div>
              <div className="mt-1 flex justify-between font-mono text-[9px] text-slate-300">
                <span>18.4 / 21.9 MB</span>
                <span>19.2 MB/s</span>
              </div>
            </div>

            <div className="flex items-center gap-2 rounded-xl border border-white/15 bg-white/10 p-2 text-[9.5px] text-slate-200">
              <Wifi className="h-3.5 w-3.5 shrink-0 text-emerald-300" />
              <span className="truncate">
                {ru ? "WebView перехват + Split APK (arm64/v7/x64)" : "Built-in WebView + Split APKs"}
              </span>
            </div>
          </div>

          <div className="flex items-center justify-around rounded-xl border border-white/15 bg-white/10 py-1.5 text-[9.5px] text-slate-200">
            <span className="inline-flex items-center gap-1 text-emerald-300">
              <Download className="h-3 w-3" />
              {ru ? "Загрузки" : "Downloads"}
            </span>
            <span className="inline-flex items-center gap-1">
              <Globe className="h-3 w-3" />
              {ru ? "Браузер" : "Browser"}
            </span>
            <span className="inline-flex items-center gap-1">
              <Smartphone className="h-3 w-3" />
              UI
            </span>
          </div>
        </div>
      </div>
    </div>
  );
}
