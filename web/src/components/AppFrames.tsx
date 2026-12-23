import { useEffect, useMemo, useState } from "react";
import {
  CheckCircle2,
  Clock,
  Download,
  Film,
  FolderOpen,
  Globe,
  Layers,
  Palette,
  Pause,
  Play,
  Plus,
  Search,
  Settings,
  ShieldCheck,
  Smartphone,
  Wifi,
} from "lucide-react";

const VERSION = "0.4.21";

export type AppThemeId = "light" | "dark" | "ocean" | "emerald" | "sunset" | "nord";

interface AppThemePalette {
  id: AppThemeId;
  label: string;
  bg: string;
  chrome: string;
  card: string;
  muted: string;
  border: string;
  fg: string;
  sub: string;
  primary: string;
  primaryFg: string;
  selection: string;
  accentDot: string;
}

const APP_THEMES: Record<AppThemeId, AppThemePalette> = {
  light: {
    id: "light",
    label: "Light",
    bg: "#ffffff",
    chrome: "#f5f5f5",
    card: "#ffffff",
    muted: "#f4f4f5",
    border: "#cbd5e1",
    fg: "#0a0a0a",
    sub: "#737373",
    primary: "#1447e6",
    primaryFg: "#eff6ff",
    selection: "rgba(20, 71, 230, 0.11)",
    accentDot: "#1447e6",
  },
  dark: {
    id: "dark",
    label: "Dark",
    bg: "#0a0a0a",
    chrome: "#171717",
    card: "#171717",
    muted: "#26262a",
    border: "#42424a",
    fg: "#fafafa",
    sub: "#a1a1aa",
    primary: "#2b7fff",
    primaryFg: "#eff6ff",
    selection: "rgba(43, 127, 255, 0.16)",
    accentDot: "#2b7fff",
  },
  ocean: {
    id: "ocean",
    label: "Ocean",
    bg: "#f0f6fc",
    chrome: "#e6effa",
    card: "#fafdff",
    muted: "#e0ecf8",
    border: "#a2c6e6",
    fg: "#0f1d2e",
    sub: "#475f7a",
    primary: "#0284c7",
    primaryFg: "#ffffff",
    selection: "rgba(2, 132, 199, 0.16)",
    accentDot: "#0284c7",
  },
  emerald: {
    id: "emerald",
    label: "Emerald",
    bg: "#0a1411",
    chrome: "#101e19",
    card: "#101e19",
    muted: "#182e26",
    border: "#345c4d",
    fg: "#e8f7f0",
    sub: "#94b8a9",
    primary: "#10b981",
    primaryFg: "#051c14",
    selection: "rgba(16, 185, 129, 0.18)",
    accentDot: "#10b981",
  },
  sunset: {
    id: "sunset",
    label: "Sunset",
    bg: "#16101a",
    chrome: "#201826",
    card: "#201826",
    muted: "#302338",
    border: "#624672",
    fg: "#f8f0f4",
    sub: "#bea5bc",
    primary: "#f97316",
    primaryFg: "#fffaf5",
    selection: "rgba(249, 115, 22, 0.18)",
    accentDot: "#f97316",
  },
  nord: {
    id: "nord",
    label: "Nord",
    bg: "#2e3440",
    chrome: "#3b4252",
    card: "#3b4252",
    muted: "#434c5e",
    border: "#606c86",
    fg: "#eceff4",
    sub: "#cbd4e1",
    primary: "#88c0d0",
    primaryFg: "#1c222c",
    selection: "rgba(136, 192, 208, 0.22)",
    accentDot: "#88c0d0",
  },
};

const THEME_ORDER: AppThemeId[] = ["light", "dark", "ocean", "emerald", "sunset", "nord"];

interface DemoDownloadRow {
  id: string;
  tag: string;
  name: string;
  kind: string;
  pct: number;
  doneBytesMB: number;
  totalBytesMB: number;
  speedMBs: number;
  threads: number;
  eta: string;
  status: "downloading" | "completed" | "paused" | "queued";
  category: "all" | "torrents" | "video" | "queues";
  logs: string[];
}

const INITIAL_ROWS: DemoDownloadRow[] = [
  {
    id: "ubuntu",
    tag: "ISO",
    name: "ubuntu-24.04.1-desktop-amd64.iso",
    kind: "HTTP • 16 THR",
    pct: 68.4,
    doneBytesMB: 4085,
    totalBytesMB: 5980,
    speedMBs: 46.2,
    threads: 16,
    eta: "00:41",
    status: "downloading",
    category: "all",
    logs: [
      "[14:22:01] HTTP 206 Partial Content · Accept-Ranges: bytes",
      "[14:22:02] Connected 16 range workers with TLS session reuse",
      "[14:22:18] Segment #1–#12 synced · SHA-256 tail verified",
    ],
  },
  {
    id: "arch",
    tag: "TOR",
    name: "archlinux-2026.12.01-x86_64.iso.torrent",
    kind: "TORRENT • uTP",
    pct: 76.4,
    doneBytesMB: 923,
    totalBytesMB: 1208,
    speedMBs: 24.8,
    threads: 18,
    eta: "00:11",
    status: "downloading",
    category: "torrents",
    logs: [
      "[14:21:40] DHT + PEX peer discovery active (18 seeds / 42 peers)",
      "[14:22:09] uTP congestion window tuned · 0 choked pieces",
    ],
  },
  {
    id: "apk",
    tag: "APK",
    name: `VivaZipline-${VERSION}-android-arm64-v8a.apk`,
    kind: "HTTP • SHA-256",
    pct: 100,
    doneBytesMB: 21.4,
    totalBytesMB: 21.4,
    speedMBs: 0,
    threads: 8,
    eta: "Done",
    status: "completed",
    category: "all",
    logs: [
      "[14:19:44] Moved into Downloads/Programs · MOTW cleared",
      "[14:19:44] Signed APK verification passed",
    ],
  },
  {
    id: "keynote",
    tag: "HLS",
    name: "conference-keynote-4k.m3u8",
    kind: "HLS • MUXED",
    pct: 44.1,
    doneBytesMB: 840,
    totalBytesMB: 1904,
    speedMBs: 0,
    threads: 12,
    eta: "Paused",
    status: "paused",
    category: "video",
    logs: [
      "[14:18:10] Parsed 2160p H.264/AAC HLS variant playlist",
      "[14:19:02] Paused by user · 12 segments cached on disk",
    ],
  },
  {
    id: "debian",
    tag: "MAG",
    name: "debian-12.8.0-amd64-DVD-1.iso",
    kind: "MAGNET • DHT",
    pct: 100,
    doneBytesMB: 3788,
    totalBytesMB: 3788,
    speedMBs: 0,
    threads: 16,
    eta: "Done",
    status: "completed",
    category: "torrents",
    logs: ["[13:55:12] Torrent hash verified · Ratio 1.42"],
  },
];

export function DesktopWorkspaceFrame({
  dark = false,
  lang = "en",
  mode = "list",
  interactive = false,
}: {
  dark?: boolean;
  lang?: "en" | "ru";
  mode?: "list" | "inspector" | "torrents";
  interactive?: boolean;
}) {
  const ru = lang === "ru";
  const [themeId, setThemeId] = useState<AppThemeId>(dark ? "dark" : "light");
  const [cat, setCat] = useState<"all" | "active" | "completed" | "queues" | "torrents" | "video">(
    mode === "torrents" ? "torrents" : "all",
  );
  const [query, setQuery] = useState("");
  const [rows, setRows] = useState<DemoDownloadRow[]>(INITIAL_ROWS);
  const [selectedId, setSelectedId] = useState<string>(mode === "torrents" ? "arch" : "ubuntu");
  const [inspectorTab, setInspectorTab] = useState<"segments" | "chart" | "logs">(
    mode === "inspector" ? "chart" : "segments",
  );
  const [addToast, setAddToast] = useState(false);

  useEffect(() => {
    setThemeId(dark ? "dark" : "light");
  }, [dark]);

  useEffect(() => {
    if (!interactive) return;
    const timer = window.setInterval(() => {
      setRows((prev) =>
        prev.map((row) => {
          if (row.status !== "downloading") return row;
          const incMB = row.speedMBs * 0.45;
          const nextDone = row.doneBytesMB + incMB;
          if (nextDone >= row.totalBytesMB) {
            return {
              ...row,
              pct: 100,
              doneBytesMB: row.totalBytesMB,
              speedMBs: 0,
              eta: ru ? "Готово" : "Done",
              status: "completed",
            };
          }
          const nextPct = Math.min(99.9, (nextDone / row.totalBytesMB) * 100);
          return {
            ...row,
            doneBytesMB: nextDone,
            pct: nextPct,
          };
        }),
      );
    }, 900);
    return () => window.clearInterval(timer);
  }, [interactive, ru]);

  const pal = APP_THEMES[themeId];

  const filteredRows = useMemo(() => {
    const q = query.trim().toLowerCase();
    return rows.filter((r) => {
      const catOk =
        cat === "all" ||
        (cat === "active" && r.status === "downloading") ||
        (cat === "completed" && r.status === "completed") ||
        (cat === "queues" && r.status === "queued") ||
        (cat === "torrents" && r.category === "torrents") ||
        (cat === "video" && r.category === "video");
      const qOk = !q || r.name.toLowerCase().includes(q) || r.kind.toLowerCase().includes(q);
      return catOk && qOk;
    });
  }, [rows, cat, query]);

  const activeRow = useMemo(
    () => filteredRows.find((r) => r.id === selectedId) ?? filteredRows[0] ?? rows[0],
    [filteredRows, selectedId, rows],
  );

  const totalSpeed = useMemo(
    () => rows.reduce((sum, r) => sum + (r.status === "downloading" ? r.speedMBs : 0), 0),
    [rows],
  );

  const counts = useMemo(
    () => ({
      all: rows.length,
      active: rows.filter((r) => r.status === "downloading").length,
      completed: rows.filter((r) => r.status === "completed").length,
      queues: rows.filter((r) => r.status === "queued").length,
      torrents: rows.filter((r) => r.category === "torrents").length,
      video: rows.filter((r) => r.category === "video").length,
    }),
    [rows],
  );

  const catItems: {
    id: typeof cat;
    label: string;
    count: number;
    icon: typeof Download;
  }[] = [
    { id: "all", label: ru ? "Все" : "All", count: counts.all, icon: Download },
    { id: "active", label: ru ? "Активные" : "Active", count: counts.active, icon: Wifi },
    { id: "completed", label: ru ? "Готовые" : "Completed", count: counts.completed, icon: CheckCircle2 },
    { id: "queues", label: ru ? "Очереди" : "Queues", count: counts.queues, icon: Clock },
    { id: "torrents", label: ru ? "Торренты" : "Torrents", count: counts.torrents, icon: Layers },
    { id: "video", label: ru ? "Видео" : "Video", count: counts.video, icon: Film },
  ];

  const toggleRow = (id: string) => {
    setRows((prev) =>
      prev.map((r) => {
        if (r.id !== id || r.status === "completed") return r;
        const nextStatus = r.status === "downloading" ? "paused" : "downloading";
        return {
          ...r,
          status: nextStatus,
          speedMBs: nextStatus === "downloading" ? (r.id === "keynote" ? 28.4 : r.id === "arch" ? 24.8 : 46.2) : 0,
          eta: nextStatus === "downloading" ? "00:34" : ru ? "Пауза" : "Paused",
        };
      }),
    );
  };

  const addSampleDownload = () => {
    if (!interactive) return;
    const id = `custom-${Date.now()}`;
    setRows((prev) => [
      {
        id,
        tag: "ZIP",
        name: `fedora-workstation-${prev.length + 1}.iso`,
        kind: "HTTP • 16 THR",
        pct: 14.2,
        doneBytesMB: 310,
        totalBytesMB: 2180,
        speedMBs: 34.5,
        threads: 16,
        eta: "00:54",
        status: "downloading",
        category: "all",
        logs: ["[now] Added via Add URL · 16 Range workers started"],
      },
      ...prev,
    ]);
    setSelectedId(id);
    setCat("all");
    setAddToast(true);
    window.setTimeout(() => setAddToast(false), 1800);
  };

  const cycleTheme = () => {
    if (!interactive) return;
    const idx = THEME_ORDER.indexOf(themeId);
    setThemeId(THEME_ORDER[(idx + 1) % THEME_ORDER.length]);
  };

  const visibleList = interactive ? filteredRows : filteredRows.slice(0, 3);

  return (
    <div
      className="relative flex h-full w-full select-none flex-col overflow-hidden text-left transition-colors duration-200"
      style={{ backgroundColor: pal.bg, color: pal.fg }}
    >
      {/* Titlebar (mirrors internal/uiapp/titlebar.go) */}
      <div
        className="flex flex-wrap items-center justify-between gap-2 border-b px-3 py-2"
        style={{ backgroundColor: pal.chrome, borderColor: pal.border }}
      >
        <div className="flex items-center gap-2">
          <img
            src={
              themeId === "light" || themeId === "ocean" ? "./app-icon-light.svg" : "./app-icon-dark.svg"
            }
            alt=""
            className="h-4 w-4 rounded"
          />
          <span className="text-[11px] font-bold">VivaZipline</span>
          <span className="h-4 w-px" style={{ backgroundColor: pal.border }} />
          <button
            type="button"
            onClick={addSampleDownload}
            className={`inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-[10px] font-semibold transition-opacity ${
              interactive ? "cursor-pointer hover:opacity-90" : "cursor-default"
            }`}
            style={{ backgroundColor: pal.primary, color: pal.primaryFg }}
          >
            <Plus className="h-2.5 w-2.5" />
            {ru ? "Добавить" : "Add URL"}
          </button>
          {interactive && (
            <button
              type="button"
              onClick={() => toggleRow(activeRow.id)}
              disabled={activeRow.status === "completed"}
              className="hidden cursor-pointer items-center gap-1 rounded-md border px-2 py-0.5 text-[10px] font-medium disabled:opacity-45 sm:inline-flex"
              style={{ borderColor: pal.border, backgroundColor: pal.card }}
            >
              {activeRow.status === "downloading" ? (
                <Pause className="h-2.5 w-2.5" />
              ) : (
                <Play className="h-2.5 w-2.5" />
              )}
              {activeRow.status === "downloading" ? (ru ? "Пауза" : "Pause") : ru ? "Старт" : "Start"}
            </button>
          )}
        </div>

        <div
          className="hidden items-center gap-1.5 rounded-md border px-2 py-0.5 sm:flex"
          style={{ backgroundColor: pal.bg, borderColor: pal.border }}
        >
          <Search className="h-3 w-3 opacity-60" />
          {interactive ? (
            <input
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder={ru ? "Поиск загрузок и URL..." : "Filter downloads or URL..."}
              className="w-36 bg-transparent text-[10px] outline-none placeholder:opacity-55"
              style={{ color: pal.fg }}
            />
          ) : (
            <span className="text-[10px] opacity-60">
              {ru ? "Поиск загрузок и URL..." : "Filter downloads or URL..."}
            </span>
          )}
        </div>

        <div className="flex items-center gap-1.5">
          <span
            className="rounded px-1.5 py-0.5 font-mono text-[10px] font-semibold"
            style={{ backgroundColor: pal.selection, color: pal.primary }}
          >
            {totalSpeed.toFixed(1)} MB/s
          </span>
          <button
            type="button"
            onClick={cycleTheme}
            title={interactive ? "Switch app theme" : undefined}
            className={`inline-flex items-center gap-1 rounded-md border px-2 py-0.5 text-[10px] font-medium ${
              interactive ? "cursor-pointer hover:opacity-85" : "cursor-default"
            }`}
            style={{ backgroundColor: pal.bg, borderColor: pal.border }}
          >
            <Palette className="h-2.5 w-2.5" style={{ color: pal.primary }} />
            <span>{pal.label}</span>
          </button>
        </div>
      </div>

      {/* Body */}
      <div className="grid min-h-0 flex-1 grid-cols-[136px_1fr] sm:grid-cols-[172px_1fr]">
        {/* Sidebar */}
        <div
          className="flex flex-col justify-between border-r p-2.5"
          style={{ backgroundColor: pal.chrome, borderColor: pal.border }}
        >
          <div className="space-y-1">
            <div className="px-2 pb-1 text-[9px] font-bold uppercase tracking-wider" style={{ color: pal.sub }}>
              {ru ? "Категории" : "Categories"}
            </div>
            {catItems.map((c) => {
              const active = cat === c.id;
              const Icon = c.icon;
              return (
                <button
                  key={c.id}
                  type="button"
                  onClick={() => interactive && setCat(c.id)}
                  className={`flex w-full items-center justify-between rounded-md border px-2 py-1 text-[10.5px] font-medium transition-colors ${
                    interactive ? "cursor-pointer" : "cursor-default"
                  }`}
                  style={
                    active
                      ? { backgroundColor: pal.selection, borderColor: pal.primary, color: pal.primary }
                      : { borderColor: "transparent", color: pal.fg }
                  }
                >
                  <span className="inline-flex min-w-0 items-center gap-1.5 truncate">
                    <Icon className="h-3 w-3 shrink-0" />
                    <span className="truncate">{c.label}</span>
                  </span>
                  <span
                    className="rounded-full px-1.5 py-0.5 font-mono text-[9px]"
                    style={{
                      backgroundColor: active ? pal.primary : pal.muted,
                      color: active ? pal.primaryFg : pal.sub,
                    }}
                  >
                    {c.count}
                  </span>
                </button>
              );
            })}
          </div>

          <div className="space-y-1.5 pt-2">
            <div
              className="flex items-center gap-1.5 rounded-md border px-2 py-1.5 text-[9.5px]"
              style={{ backgroundColor: pal.bg, borderColor: pal.border }}
            >
              <span className="h-2 w-2 shrink-0 rounded-full" style={{ backgroundColor: pal.primary }} />
              <span className="truncate font-medium">
                {ru ? "Браузер: Подключен" : "Browser: Connected"}
              </span>
            </div>
            <div
              className="flex items-center justify-center gap-1 rounded border py-1 text-[9.5px]"
              style={{ borderColor: pal.border, color: pal.sub }}
            >
              <Settings className="h-2.5 w-2.5" />
              {ru ? "Настройки" : "Settings"}
            </div>
          </div>
        </div>

        {/* Download List + Bottom Inspector */}
        <div className="flex min-h-0 flex-col justify-between p-3">
          <div className="space-y-2 overflow-y-auto pr-0.5">
            {visibleList.map((r) => {
              const selected = activeRow.id === r.id;
              return (
                <div
                  key={r.id}
                  onClick={() => interactive && setSelectedId(r.id)}
                  className={`rounded-lg border p-2.5 transition-colors ${
                    interactive ? "cursor-pointer" : ""
                  }`}
                  style={{
                    backgroundColor: selected ? pal.selection : pal.card,
                    borderColor: selected ? pal.primary : pal.border,
                  }}
                >
                  <div className="flex items-center justify-between gap-2">
                    <div className="flex min-w-0 items-center gap-2">
                      <span
                        className="flex h-7 w-7 shrink-0 items-center justify-center rounded-md font-mono text-[8.5px] font-bold"
                        style={{ backgroundColor: pal.muted, color: pal.primary }}
                      >
                        {r.tag}
                      </span>
                      <div className="min-w-0">
                        <div className="truncate text-[11px] font-semibold">{r.name}</div>
                        <div className="font-mono text-[9px]" style={{ color: pal.sub }}>
                          {r.kind} · {r.doneBytesMB.toFixed(0)} / {r.totalBytesMB.toFixed(0)} MB
                          {r.speedMBs > 0 ? ` · ${r.speedMBs.toFixed(1)} MB/s` : ""} · {r.eta}
                        </div>
                      </div>
                    </div>
                    <div className="flex shrink-0 items-center gap-1.5">
                      <span
                        className="rounded-full px-1.5 py-0.5 font-mono text-[9.5px] font-bold"
                        style={{
                          backgroundColor: r.status === "paused" ? pal.muted : pal.selection,
                          color: r.status === "paused" ? pal.sub : pal.primary,
                        }}
                      >
                        {r.pct.toFixed(1)}%
                      </span>
                      <button
                        type="button"
                        onClick={(e) => {
                          if (!interactive) return;
                          e.stopPropagation();
                          toggleRow(r.id);
                        }}
                        className={`flex h-5 w-5 items-center justify-center rounded border ${
                          interactive ? "cursor-pointer hover:opacity-80" : "cursor-default"
                        }`}
                        style={{ borderColor: pal.border, backgroundColor: pal.bg }}
                      >
                        {r.status === "completed" ? (
                          <FolderOpen className="h-2.5 w-2.5" />
                        ) : r.status === "downloading" ? (
                          <Pause className="h-2.5 w-2.5" />
                        ) : (
                          <Play className="h-2.5 w-2.5" />
                        )}
                      </button>
                    </div>
                  </div>
                  <div className="mt-1.5 h-1.5 w-full overflow-hidden rounded-full" style={{ backgroundColor: pal.muted }}>
                    <div
                      className="h-full rounded-full transition-all duration-300"
                      style={{ width: `${r.pct}%`, backgroundColor: pal.primary }}
                    />
                  </div>
                </div>
              );
            })}
          </div>

          {/* Bottom Inspector */}
          <div className="mt-2 rounded-lg border p-2.5" style={{ backgroundColor: pal.chrome, borderColor: pal.border }}>
            <div className="mb-2 flex items-center justify-between text-[10px]">
              <div className="flex gap-2 font-semibold">
                {(
                  [
                    ["segments", ru ? `Сегменты (${activeRow.threads})` : `Segments (${activeRow.threads})`],
                    ["chart", ru ? "График скорости" : "Speed Chart"],
                    ["logs", ru ? "Логи подключений" : "Connection Logs"],
                  ] as const
                ).map(([tabKey, tabTitle]) => {
                  const active = inspectorTab === tabKey;
                  return (
                    <button
                      key={tabKey}
                      type="button"
                      onClick={() => interactive && setInspectorTab(tabKey)}
                      className={`rounded px-1.5 py-0.5 transition-colors ${
                        interactive ? "cursor-pointer" : "cursor-default"
                      }`}
                      style={
                        active
                          ? { backgroundColor: pal.selection, color: pal.primary }
                          : { color: pal.sub }
                      }
                    >
                      {tabTitle}
                    </button>
                  );
                })}
              </div>
              <span className="hidden font-mono text-[9.5px] sm:inline" style={{ color: pal.sub }}>
                {activeRow.speedMBs > 0 ? `${activeRow.speedMBs.toFixed(1)} MB/s` : activeRow.eta}
              </span>
            </div>

            {inspectorTab === "chart" ? (
              <svg viewBox="0 0 400 58" className="h-14 w-full">
                <defs>
                  <linearGradient id={`inspFill-${pal.id}`} x1="0" y1="0" x2="0" y2="1">
                    <stop offset="0%" stopColor={pal.primary} stopOpacity="0.35" />
                    <stop offset="100%" stopColor={pal.primary} stopOpacity="0.02" />
                  </linearGradient>
                </defs>
                <path
                  d="M0,58 L0,42 L40,34 L80,38 L120,22 L160,26 L200,15 L240,18 L280,10 L320,14 L360,8 L400,11 L400,58 Z"
                  fill={`url(#inspFill-${pal.id})`}
                />
                <polyline
                  fill="none"
                  stroke={pal.primary}
                  strokeWidth="2"
                  points="0,42 40,34 80,38 120,22 160,26 200,15 240,18 280,10 320,14 360,8 400,11"
                />
              </svg>
            ) : inspectorTab === "logs" ? (
              <div
                className="space-y-1 rounded border p-2 font-mono text-[9px]"
                style={{ backgroundColor: pal.bg, borderColor: pal.border, color: pal.sub }}
              >
                {activeRow.logs.map((line) => (
                  <div key={line} className="truncate">
                    {line}
                  </div>
                ))}
              </div>
            ) : (
              <div className="grid grid-cols-8 gap-1">
                {[100, 100, 88, 72, 100, 64, 48, 92, 100, 56, 38, 79, 95, 42, 61, 24].map((p, idx) => (
                  <div key={idx} className="h-3 overflow-hidden rounded-sm" style={{ backgroundColor: pal.muted }}>
                    <div
                      className="h-full transition-all duration-300"
                      style={{
                        width: `${activeRow.status === "completed" ? 100 : p}%`,
                        backgroundColor: p === 100 || activeRow.status === "completed" ? pal.primary : `${pal.primary}aa`,
                      }}
                    />
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>
      </div>

      {addToast && (
        <div
          className="absolute right-3 bottom-3 rounded-md border px-2.5 py-1.5 text-[10px] font-medium shadow-lg"
          style={{ backgroundColor: pal.card, borderColor: pal.primary, color: pal.fg }}
        >
          {ru ? "Добавлено в очередь загрузок" : "Added to download queue"}
        </div>
      )}
    </div>
  );
}

export function AndroidAndExtensionsFrame({
  dark = false,
  lang = "en",
}: {
  dark?: boolean;
  lang?: "en" | "ru";
}) {
  const ru = lang === "ru";
  const pal = APP_THEMES[dark ? "dark" : "light"];
  return (
    <div
      className="grid h-full w-full select-none grid-cols-1 gap-4 p-4 sm:grid-cols-[1.1fr_0.9fr]"
      style={{
        backgroundColor: pal.bg,
        color: pal.fg,
      }}
    >
      {/* Left: Browser Extension Bridge & Native Host */}
      <div
        className="flex flex-col justify-between rounded-xl border p-3.5"
        style={{ backgroundColor: pal.chrome, borderColor: pal.border }}
      >
        <div className="space-y-2.5">
          <div className="flex items-center justify-between">
            <span className="inline-flex items-center gap-1.5 text-xs font-semibold" style={{ color: pal.primary }}>
              <Globe className="h-3.5 w-3.5" />
              {ru ? "Мост браузеров (MV3 / Firefox)" : "Browser Extensions (MV3 / Firefox)"}
            </span>
            <span
              className="rounded-full px-2 py-0.5 font-mono text-[9.5px] font-semibold"
              style={{ backgroundColor: pal.selection, color: pal.primary }}
            >
              Native Messaging
            </span>
          </div>

          <div className="space-y-2 text-[10.5px]">
            {[
              { n: "1", t: ru ? "Chrome / Edge / Firefox передают URL + Cookie + Referer" : "Chrome, Edge & Firefox forward URL + Cookie + Referer" },
              { n: "2", t: ru ? "Опция мгновенного автостарта загрузки" : "Optional instant download auto-start toggle" },
              { n: "3", t: ru ? "Перехват .torrent, magnet: и видеопотоков HLS" : "Automatic .torrent, magnet: and HLS stream capture" },
            ].map((s) => (
              <div
                key={s.n}
                className="flex items-start gap-2 rounded-lg border p-2"
                style={{ backgroundColor: pal.card, borderColor: pal.border }}
              >
                <span
                  className="flex h-4 w-4 shrink-0 items-center justify-center rounded-full text-[9.5px] font-bold"
                  style={{ backgroundColor: pal.primary, color: pal.primaryFg }}
                >
                  {s.n}
                </span>
                <span>{s.t}</span>
              </div>
            ))}
          </div>
        </div>

        <div
          className="mt-2 flex items-center justify-between rounded-lg border px-2.5 py-1.5 text-[10px]"
          style={{ backgroundColor: pal.selection, borderColor: pal.primary }}
        >
          <span className="inline-flex items-center gap-1.5 font-medium" style={{ color: pal.primary }}>
            <ShieldCheck className="h-3.5 w-3.5" />
            {ru ? "Очистка Zone.Identifier (MOTW)" : "Automatic MOTW cleanup"}
          </span>
          <span className="font-mono font-semibold" style={{ color: pal.primary }}>
            SHA-256
          </span>
        </div>
      </div>

      {/* Right: Android Client Preview */}
      <div className="flex items-center justify-center">
        <div
          className="flex h-full max-h-[300px] w-full max-w-[230px] flex-col justify-between rounded-2xl border p-3 shadow-xl"
          style={{ backgroundColor: pal.chrome, borderColor: pal.border }}
        >
          <div
            className="flex items-center justify-between rounded-xl border px-2.5 py-1.5"
            style={{ backgroundColor: pal.card, borderColor: pal.border }}
          >
            <div className="flex items-center gap-1.5">
              <img src={dark ? "./app-icon-dark.svg" : "./app-icon-light.svg"} alt="" className="h-4 w-4" />
              <span className="text-[11px] font-bold">VivaZipline</span>
            </div>
            <span
              className="rounded-full px-2 py-0.5 font-mono text-[9px] font-semibold"
              style={{ backgroundColor: pal.selection, color: pal.primary }}
            >
              Android
            </span>
          </div>

          <div className="space-y-2 py-2">
            <div className="rounded-xl border p-2.5" style={{ backgroundColor: pal.card, borderColor: pal.border }}>
              <div className="flex items-center justify-between text-[10px]">
                <span className="font-semibold">release-arm64.apk</span>
                <span className="font-mono font-semibold" style={{ color: pal.primary }}>
                  84%
                </span>
              </div>
              <div className="mt-1.5 h-1.5 overflow-hidden rounded-full" style={{ backgroundColor: pal.muted }}>
                <div className="h-full w-[84%] rounded-full" style={{ backgroundColor: pal.primary }} />
              </div>
              <div className="mt-1 flex justify-between font-mono text-[9px]" style={{ color: pal.sub }}>
                <span>18.4 / 21.9 MB</span>
                <span>19.2 MB/s</span>
              </div>
            </div>

            <div
              className="flex items-center gap-2 rounded-xl border p-2 text-[9.5px]"
              style={{ backgroundColor: pal.card, borderColor: pal.border }}
            >
              <Wifi className="h-3.5 w-3.5 shrink-0" style={{ color: pal.primary }} />
              <span className="truncate">
                {ru ? "Share из внешнего браузера + Split APK" : "External Browser Share + Split APKs"}
              </span>
            </div>
          </div>

          <div
            className="flex items-center justify-around rounded-xl border py-1.5 text-[9.5px]"
            style={{ backgroundColor: pal.card, borderColor: pal.border, color: pal.sub }}
          >
            <span className="inline-flex items-center gap-1 font-semibold" style={{ color: pal.primary }}>
              <Download className="h-3 w-3" />
              {ru ? "Загрузки" : "Downloads"}
            </span>
            <span className="inline-flex items-center gap-1">
              <Smartphone className="h-3 w-3" />
              {ru ? "Настройки" : "Settings"}
            </span>
          </div>
        </div>
      </div>
    </div>
  );
}
