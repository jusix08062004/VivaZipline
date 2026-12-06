import { useEffect, useMemo, useState } from "react";
import { Pause, Play, Plus, Search } from "lucide-react";
import { APP_VERSION, COPY, Lang, THEMES, ThemeId } from "../data";

interface DemoItem {
  id: number;
  name: string;
  kind: "http" | "torrent" | "hls";
  status: "downloading" | "paused" | "completed";
  totalMb: number;
  doneMb: number;
  speedMbps: number;
  baseSpeed: number;
  conns: number;
  segs: number[];
}

const INITIAL_ITEMS: DemoItem[] = [
  {
    id: 1,
    name: "ubuntu-24.04.1-desktop-amd64.iso",
    kind: "http",
    status: "downloading",
    totalMb: 5840,
    doneMb: 3420,
    speedMbps: 44.2,
    baseSpeed: 44.2,
    conns: 16,
    segs: [1, 1, 0.86, 0.71, 1, 0.65, 0.49, 0.92, 1, 0.54, 0.36, 0.78, 0.95, 0.41, 0.62, 0.2],
  },
  {
    id: 2,
    name: `VivaZipline-${APP_VERSION}-android-arm64-v8a.apk`,
    kind: "http",
    status: "completed",
    totalMb: 20.9,
    doneMb: 20.9,
    speedMbps: 0,
    baseSpeed: 19.5,
    conns: 8,
    segs: Array(16).fill(1),
  },
  {
    id: 3,
    name: "archlinux-2026.12.01-x86_64.iso.torrent",
    kind: "torrent",
    status: "downloading",
    totalMb: 1180,
    doneMb: 792,
    speedMbps: 24.8,
    baseSpeed: 24.8,
    conns: 24,
    segs: [1, 0.92, 0.81, 1, 0.55, 0.44, 0.96, 0.7, 0.38, 0.88, 0.66, 0.72, 0.25, 0.91, 0.59, 0.49],
  },
  {
    id: 4,
    name: "conference-keynote-4k-hdr.m3u8",
    kind: "hls",
    status: "paused",
    totalMb: 1860,
    doneMb: 820,
    speedMbps: 0,
    baseSpeed: 31.2,
    conns: 12,
    segs: [1, 1, 1, 1, 1, 0.82, 0.65, 0.4, 0.2, 0, 0, 0, 0, 0, 0, 0],
  },
];

const EXTRA_SAMPLES = [
  { name: "debian-12.8.0-amd64-netinst.iso.torrent", kind: "torrent" as const, totalMb: 660, baseSpeed: 22.4, conns: 24 },
  { name: "blender-4.3.2-linux-x64.tar.xz", kind: "http" as const, totalMb: 365, baseSpeed: 29.8, conns: 16 },
  { name: "go-1.26.0.windows-amd64.msi", kind: "http" as const, totalMb: 158, baseSpeed: 36.4, conns: 16 },
  { name: "viva-showcase-reel-1080p.m3u8", kind: "hls" as const, totalMb: 490, baseSpeed: 27.9, conns: 12 },
];

interface LiveDemoProps {
  lang: Lang;
  themeId: ThemeId;
  onThemeChange: (id: ThemeId) => void;
  onNotify: (title: string, sub?: string) => void;
}

export function LiveDemo({ lang, themeId, onThemeChange, onNotify }: LiveDemoProps) {
  const s = COPY[lang];
  const [items, setItems] = useState<DemoItem[]>(INITIAL_ITEMS);
  const [selectedId, setSelectedId] = useState<number>(1);
  const [category, setCategory] = useState<number>(0);
  const [query, setQuery] = useState<string>("");
  const [tab, setTab] = useState<number>(0);
  const [nextId, setNextId] = useState<number>(5);
  const [chartSamples, setChartSamples] = useState<number[]>([
    34.2, 41.5, 48.0, 55.2, 61.8, 59.4, 63.1, 67.5, 64.0, 68.2, 69.0,
  ]);

  const anyRunning = items.some((i) => i.status === "downloading");

  useEffect(() => {
    if (!anyRunning) return;
    let tick = 0;
    const id = window.setInterval(() => {
      tick += 1;
      let totalSpeed = 0;
      setItems((prev) =>
        prev.map((it, idx) => {
          if (it.status !== "downloading") return it;
          const wave = 1 + 0.12 * Math.sin(tick * 0.7 + idx);
          const speed = Number((it.baseSpeed * wave).toFixed(1));
          totalSpeed += speed;
          const nextDone = it.doneMb + speed * 0.85;
          if (nextDone >= it.totalMb) {
            return {
              ...it,
              doneMb: it.totalMb,
              speedMbps: 0,
              status: "completed",
              segs: Array(16).fill(1),
            };
          }
          const frac = nextDone / Math.max(it.totalMb, 1);
          return {
            ...it,
            doneMb: nextDone,
            speedMbps: speed,
            segs: it.segs.map((_, si) => Math.min(1, Math.max(0.05, frac * 1.1 + (si % 4) * 0.05))),
          };
        }),
      );
      setChartSamples((prev) => {
        const nextVal = Number((totalSpeed || 64).toFixed(1));
        const next = [...prev, nextVal];
        return next.length > 28 ? next.slice(next.length - 28) : next;
      });
    }, 650);
    return () => window.clearInterval(id);
  }, [anyRunning]);

  const counts = useMemo(() => {
    return [
      items.length,
      items.filter((i) => i.status === "downloading").length,
      items.filter((i) => i.status === "completed").length,
      items.filter((i) => i.kind === "torrent").length,
      items.filter((i) => i.kind === "hls").length,
    ];
  }, [items]);

  const aggSpeed = useMemo(
    () => items.reduce((sum, it) => (it.status === "downloading" ? sum + it.speedMbps : sum), 0),
    [items],
  );

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    return items.filter((it) => {
      if (category === 1 && it.status !== "downloading") return false;
      if (category === 2 && it.status !== "completed") return false;
      if (category === 3 && it.kind !== "torrent") return false;
      if (category === 4 && it.kind !== "hls") return false;
      if (q && !it.name.toLowerCase().includes(q)) return false;
      return true;
    });
  }, [items, category, query]);

  const selected = items.find((i) => i.id === selectedId) ?? items[0];

  const handleAddDemo = () => {
    const pick = EXTRA_SAMPLES[(nextId - 5) % EXTRA_SAMPLES.length];
    const item: DemoItem = {
      id: nextId,
      name: pick.name,
      kind: pick.kind,
      status: "downloading",
      totalMb: pick.totalMb,
      doneMb: Number((pick.totalMb * 0.08).toFixed(1)),
      speedMbps: pick.baseSpeed,
      baseSpeed: pick.baseSpeed,
      conns: pick.conns,
      segs: [0.35, 0.22, 0.14, 0.06, 0.2, 0.09, 0.04, 0, 0.15, 0.07, 0, 0, 0.08, 0, 0, 0],
    };
    setItems((prev) => [item, ...prev]);
    setSelectedId(item.id);
    setNextId((n) => n + 1);
    onNotify(s.demoAddedToast, pick.name);
  };

  const toggleItem = (id: number) => {
    setItems((prev) =>
      prev.map((it) => {
        if (it.id !== id || it.status === "completed") return it;
        const nextStatus = it.status === "downloading" ? "paused" : "downloading";
        return { ...it, status: nextStatus, speedMbps: nextStatus === "downloading" ? it.baseSpeed : 0 };
      }),
    );
  };

  const toggleAll = () => {
    if (anyRunning) {
      setItems((prev) => prev.map((it) => (it.status === "downloading" ? { ...it, status: "paused", speedMbps: 0 } : it)));
    } else {
      setItems((prev) =>
        prev.map((it) => (it.status === "paused" ? { ...it, status: "downloading", speedMbps: it.baseSpeed } : it)),
      );
    }
  };

  // Build responsive SVG path for Speed Chart
  const maxChart = Math.max(...chartSamples, 20);
  const svgW = 640;
  const svgH = 120;
  const linePts = chartSamples
    .map((val, i) => {
      const x = (i / Math.max(chartSamples.length - 1, 1)) * svgW;
      const y = svgH - (val / maxChart) * (svgH - 16) - 8;
      return `${x.toFixed(1)},${y.toFixed(1)}`;
    })
    .join(" ");
  const areaPath = `M 0,${svgH} L ${linePts} L ${svgW},${svgH} Z`;

  return (
    <div
      className="overflow-hidden rounded-2xl border shadow-sm transition-colors"
      style={{ backgroundColor: "var(--card)", borderColor: "var(--border)" }}
    >
      {/* Toolbar */}
      <div
        className="flex flex-wrap items-center gap-2.5 border-b px-4 py-3"
        style={{ backgroundColor: "var(--chrome)", borderColor: "var(--border)" }}
      >
        <div className="flex items-center gap-2.5">
          <img src="./logo.svg" alt="VivaZipline" className="h-5 w-5" />
          <span className="text-sm font-bold tracking-tight">VivaZipline {APP_VERSION}</span>
          {aggSpeed > 0 && (
            <span
              className="rounded-full px-2.5 py-0.5 font-mono text-xs font-semibold"
              style={{ backgroundColor: "var(--selection)", color: "var(--primary)" }}
            >
              {aggSpeed.toFixed(1)} MB/s
            </span>
          )}
        </div>

        <div className="ml-auto flex flex-wrap items-center gap-2">
          <div
            className="flex items-center gap-1.5 rounded-lg border px-2.5 py-1.5"
            style={{ backgroundColor: "var(--bg)", borderColor: "var(--border)" }}
          >
            <Search className="h-3.5 w-3.5 opacity-60" />
            <input
              type="text"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder={s.demoFilter}
              className="w-36 bg-transparent text-xs outline-none placeholder:opacity-60 sm:w-44"
            />
          </div>
          <button
            type="button"
            onClick={handleAddDemo}
            className="inline-flex cursor-pointer items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-semibold transition hover:opacity-90"
            style={{ backgroundColor: "var(--primary)", color: "var(--primary-fg)" }}
          >
            <Plus className="h-3.5 w-3.5" />
            <span>{s.demoAdd}</span>
          </button>
          <button
            type="button"
            onClick={toggleAll}
            className="inline-flex cursor-pointer items-center gap-1.5 rounded-lg border px-3 py-1.5 text-xs font-medium transition hover:opacity-80"
            style={{ backgroundColor: "var(--bg)", borderColor: "var(--border)" }}
          >
            {anyRunning ? <Pause className="h-3.5 w-3.5" /> : <Play className="h-3.5 w-3.5" />}
            <span>{anyRunning ? s.demoPauseAll : s.demoResumeAll}</span>
          </button>
        </div>
      </div>

      {/* Theme Selector Bar */}
      <div
        className="flex flex-wrap items-center gap-2 border-b px-4 py-2"
        style={{ backgroundColor: "var(--bg)", borderColor: "var(--border)" }}
      >
        <span className="text-xs font-semibold" style={{ color: "var(--fg-muted)" }}>
          {s.demoTheme}:
        </span>
        <div className="flex flex-wrap gap-1.5">
          {THEMES.map((th) => {
            const active = th.id === themeId;
            return (
              <button
                key={th.id}
                type="button"
                onClick={() => onThemeChange(th.id)}
                className="inline-flex cursor-pointer items-center gap-1.5 rounded-md border px-2.5 py-1 text-xs font-medium transition"
                style={
                  active
                    ? { backgroundColor: "var(--primary)", borderColor: "var(--primary)", color: "var(--primary-fg)" }
                    : { backgroundColor: "var(--card)", borderColor: "var(--border)", color: "var(--fg)" }
                }
              >
                <span className="h-2 w-2 rounded-full" style={{ backgroundColor: th.swatch }} />
                <span>{lang === "ru" ? th.ru : th.en}</span>
              </button>
            );
          })}
        </div>
      </div>

      {/* Workspace Body */}
      <div className="grid md:grid-cols-[204px_1fr]">
        {/* Sidebar */}
        <aside
          className="flex flex-wrap gap-1.5 border-b p-3 md:flex-col md:border-r md:border-b-0"
          style={{ backgroundColor: "var(--chrome)", borderColor: "var(--border)" }}
        >
          {s.demoCats.map((label, idx) => {
            const active = category === idx;
            return (
              <button
                key={label}
                type="button"
                onClick={() => setCategory(idx)}
                className="flex cursor-pointer items-center justify-between gap-2 rounded-lg px-2.5 py-1.5 text-left text-xs font-semibold transition"
                style={
                  active
                    ? { backgroundColor: "var(--selection)", color: "var(--primary)" }
                    : { color: "var(--fg-muted)" }
                }
              >
                <span>{label}</span>
                <span
                  className="rounded-full px-2 py-0.5 font-mono text-[11px]"
                  style={{ backgroundColor: "var(--muted)", color: active ? "var(--primary)" : "var(--fg-muted)" }}
                >
                  {counts[idx]}
                </span>
              </button>
            );
          })}
        </aside>

        {/* Downloads + Inspector */}
        <div className="flex flex-col gap-3 p-3.5">
          <div className="flex flex-col gap-2">
            {filtered.map((it) => {
              const frac = Math.min(1, Math.max(0, it.doneMb / Math.max(it.totalMb, 1)));
              const pct = (frac * 100).toFixed(1);
              const isSelected = selected?.id === it.id;
              const statusColor =
                it.status === "completed"
                  ? "var(--success)"
                  : it.status === "downloading"
                    ? "var(--primary)"
                    : "var(--fg-muted)";
              const remSec =
                it.status === "downloading" && it.speedMbps > 0
                  ? Math.max(1, Math.round((it.totalMb - it.doneMb) / (it.speedMbps * 0.85)))
                  : 0;

              return (
                <div
                  key={it.id}
                  onClick={() => setSelectedId(it.id)}
                  className="cursor-pointer rounded-xl border p-3 transition"
                  style={{
                    backgroundColor: isSelected ? "var(--selection)" : "var(--bg)",
                    borderColor: isSelected ? "var(--primary)" : "var(--border)",
                  }}
                >
                  <div className="flex items-center gap-2.5">
                    <span
                      className="rounded px-1.5 py-0.5 font-mono text-[10px] font-bold uppercase"
                      style={{ backgroundColor: "var(--muted)", color: statusColor }}
                    >
                      {it.kind}
                    </span>
                    <span className="min-w-0 flex-1 truncate text-sm font-semibold">{it.name}</span>
                    <span className="font-mono text-xs font-bold" style={{ color: statusColor }}>
                      {pct}%
                    </span>
                    {it.status !== "completed" && (
                      <button
                        type="button"
                        onClick={(e) => {
                          e.stopPropagation();
                          toggleItem(it.id);
                        }}
                        className="inline-flex h-7 w-7 cursor-pointer items-center justify-center rounded-md border transition hover:opacity-80"
                        style={{ backgroundColor: "var(--card)", borderColor: "var(--border)" }}
                      >
                        {it.status === "downloading" ? (
                          <Pause className="h-3.5 w-3.5" />
                        ) : (
                          <Play className="h-3.5 w-3.5" />
                        )}
                      </button>
                    )}
                  </div>

                  <div className="mt-2 h-1.5 w-full overflow-hidden rounded-full" style={{ backgroundColor: "var(--muted)" }}>
                    <div
                      className="h-full rounded-full transition-all duration-300"
                      style={{ width: `${pct}%`, backgroundColor: statusColor }}
                    />
                  </div>

                  <div className="mt-2 flex flex-wrap items-center justify-between gap-2 text-xs">
                    <div className="flex items-center gap-2">
                      <span className="font-mono" style={{ color: "var(--fg-muted)" }}>
                        {it.doneMb.toFixed(1)} / {it.totalMb.toFixed(1)} MB
                      </span>
                      <span style={{ color: "var(--fg-muted)" }}>•</span>
                      <span className="font-semibold" style={{ color: statusColor }}>
                        {it.status === "downloading"
                          ? s.demoRunning
                          : it.status === "completed"
                            ? s.demoCompleted
                            : s.demoPaused}
                      </span>
                    </div>
                    {it.status === "downloading" && it.speedMbps > 0 ? (
                      <span className="font-mono font-medium" style={{ color: "var(--primary)" }}>
                        {it.speedMbps.toFixed(1)} MB/s • {String(Math.floor(remSec / 60)).padStart(2, "0")}:
                        {String(remSec % 60).padStart(2, "0")} • {it.conns} thr
                      </span>
                    ) : it.status === "completed" ? (
                      <span className="font-semibold" style={{ color: "var(--success)" }}>
                        {s.demoDone}
                      </span>
                    ) : null}
                  </div>
                </div>
              );
            })}
          </div>

          {/* Inspector */}
          {selected && (
            <div className="border-t pt-3" style={{ borderColor: "var(--border)" }}>
              <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
                <div className="flex gap-1">
                  {s.demoTabs.map((label, idx) => {
                    const active = tab === idx;
                    return (
                      <button
                        key={label}
                        type="button"
                        onClick={() => setTab(idx)}
                        className="cursor-pointer rounded-md px-2.5 py-1 text-xs font-semibold transition"
                        style={
                          active
                            ? { backgroundColor: "var(--selection)", color: "var(--primary)" }
                            : { color: "var(--fg-muted)" }
                        }
                      >
                        {label}
                      </button>
                    );
                  })}
                </div>
                <span className="truncate font-mono text-[11px]" style={{ color: "var(--fg-muted)" }}>
                  {selected.name}
                </span>
              </div>

              {tab === 0 && (
                <div className="grid grid-cols-4 gap-1.5 sm:grid-cols-8">
                  {selected.segs.map((fill, i) => (
                    <div
                      key={i}
                      className="rounded-md border p-1.5"
                      style={{ backgroundColor: "var(--bg)", borderColor: "var(--border)" }}
                    >
                      <div className="font-mono text-[10px]" style={{ color: "var(--fg-muted)" }}>
                        #{String(i + 1).padStart(2, "0")}
                      </div>
                      <div className="mt-1 h-1.5 w-full overflow-hidden rounded" style={{ backgroundColor: "var(--muted)" }}>
                        <div
                          className="h-full rounded transition-all duration-300"
                          style={{
                            width: `${Math.round(fill * 100)}%`,
                            backgroundColor: fill >= 0.99 ? "var(--success)" : "var(--primary)",
                          }}
                        />
                      </div>
                    </div>
                  ))}
                </div>
              )}

              {tab === 1 && (
                <div
                  className="rounded-xl border p-3"
                  style={{ backgroundColor: "var(--bg)", borderColor: "var(--border)" }}
                >
                  <svg viewBox={`0 0 ${svgW} ${svgH}`} className="h-28 w-full overflow-visible">
                    <defs>
                      <linearGradient id="speedFill" x1="0" y1="0" x2="0" y2="1">
                        <stop offset="0%" stopColor="var(--primary)" stopOpacity="0.32" />
                        <stop offset="100%" stopColor="var(--primary)" stopOpacity="0.02" />
                      </linearGradient>
                    </defs>
                    <path d={areaPath} fill="url(#speedFill)" />
                    <polyline
                      fill="none"
                      stroke="var(--primary)"
                      strokeWidth="2.5"
                      strokeLinejoin="round"
                      strokeLinecap="round"
                      points={linePts}
                    />
                  </svg>
                </div>
              )}

              {tab === 2 && (
                <div className="flex flex-wrap gap-2">
                  {[
                    `Connections: ${selected.conns}`,
                    `Protocol: ${selected.kind.toUpperCase()}`,
                    "Resumable: HTTP 206 Partial Content",
                    "Hash Check: SHA-256",
                  ].map((chip) => (
                    <span
                      key={chip}
                      className="rounded-md border px-2.5 py-1 font-mono text-xs"
                      style={{ backgroundColor: "var(--bg)", borderColor: "var(--border)" }}
                    >
                      {chip}
                    </span>
                  ))}
                </div>
              )}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
