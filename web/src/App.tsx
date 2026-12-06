import { useEffect, useState } from "react";
import { Check, Copy, Download, ExternalLink, Github, Moon, Play, Sun, Terminal } from "lucide-react";
import { LiveDemo } from "./components/LiveDemo";
import {
  APP_VERSION,
  COPY,
  ISSUES_URL,
  LATEST_RELEASE_URL,
  LICENSE_URL,
  Lang,
  RELEASES_URL,
  REPO_URL,
  THEMES,
  ThemeId,
  VIVA_URL,
  ZIPLINE_URL,
  getCLIExamples,
  getFeatures,
  getModules,
  getPlatformGuides,
} from "./data";

export function App() {
  const [lang, setLang] = useState<Lang>("en");
  const [themeId, setThemeId] = useState<ThemeId>("light");
  const [installTab, setInstallTab] = useState<string>("windows");
  const [toast, setToast] = useState<{ title: string; sub?: string } | null>(null);

  const s = COPY[lang];
  const isDark = THEMES.find((t) => t.id === themeId)?.dark ?? false;
  const guides = getPlatformGuides(lang);
  const activeGuide = guides.find((g) => g.id === installTab) ?? guides[0];

  useEffect(() => {
    document.documentElement.setAttribute("data-theme", themeId);
  }, [themeId]);

  useEffect(() => {
    if (!toast) return;
    const t = window.setTimeout(() => setToast(null), 2600);
    return () => window.clearTimeout(t);
  }, [toast]);

  const showToast = (title: string, sub?: string) => setToast({ title, sub });

  const copyText = async (text: string) => {
    try {
      await navigator.clipboard.writeText(text);
    } catch {
      // ignore fallback in restricted frames
    }
    showToast(s.copied, text.length > 56 ? `${text.slice(0, 53)}...` : text);
  };

  return (
    <div className="min-h-screen" style={{ backgroundColor: "var(--bg)", color: "var(--fg)" }}>
      {/* Sticky Header */}
      <header
        className="sticky top-0 z-40 border-b backdrop-blur-md"
        style={{
          backgroundColor: "color-mix(in srgb, var(--chrome) 88%, transparent)",
          borderColor: "var(--border)",
        }}
      >
        <div className="mx-auto flex max-w-6xl items-center justify-between gap-3 px-4 py-2.5 sm:px-6">
          <div className="flex shrink-0 items-center gap-2.5">
            <img src="./logo.svg" alt="VivaZipline" className="h-6 w-6 shrink-0" />
            <span className="text-base font-bold tracking-tight">VivaZipline</span>
            <span
              className="rounded-full px-2 py-0.5 font-mono text-[11px] font-semibold"
              style={{ backgroundColor: "var(--selection)", color: "var(--primary)" }}
            >
              v{APP_VERSION}
            </span>
          </div>

          <nav className="hidden items-center gap-1 lg:flex">
            {[
              ["#overview", s.navOverview],
              ["#demo", s.navDemo],
              ["#features", s.navFeatures],
              ["#install", s.navInstall],
              ["#docs", s.navDocs],
            ].map(([href, label]) => (
              <a
                key={href}
                href={href}
                className="rounded-lg px-3 py-1.5 text-xs font-medium transition hover:opacity-80"
                style={{ color: "var(--fg-muted)" }}
              >
                {label}
              </a>
            ))}
          </nav>

          <div className="flex shrink-0 items-center gap-2">
            <div
              className="inline-flex rounded-lg border p-0.5"
              style={{ backgroundColor: "var(--bg)", borderColor: "var(--border)" }}
            >
              {(["en", "ru"] as Lang[]).map((code) => (
                <button
                  key={code}
                  type="button"
                  onClick={() => setLang(code)}
                  className="cursor-pointer rounded-md px-2 py-1 text-xs font-semibold uppercase transition"
                  style={
                    lang === code
                      ? { backgroundColor: "var(--primary)", color: "var(--primary-fg)" }
                      : { color: "var(--fg-muted)" }
                  }
                >
                  {code}
                </button>
              ))}
            </div>

            <button
              type="button"
              onClick={() => setThemeId(isDark ? "light" : "dark")}
              aria-label={s.demoTheme}
              className="inline-flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg border transition hover:opacity-80"
              style={{ backgroundColor: "var(--bg)", borderColor: "var(--border)" }}
            >
              {isDark ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
            </button>

            <a
              href={REPO_URL}
              target="_blank"
              rel="noreferrer"
              className="hidden items-center gap-1.5 rounded-lg border px-3 py-1.5 text-xs font-semibold transition hover:opacity-80 sm:inline-flex"
              style={{ backgroundColor: "var(--bg)", borderColor: "var(--border)" }}
            >
              <Github className="h-3.5 w-3.5" />
              <span>GitHub</span>
            </a>

            <a
              href={LATEST_RELEASE_URL}
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-semibold transition hover:opacity-90"
              style={{ backgroundColor: "var(--primary)", color: "var(--primary-fg)" }}
            >
              <Download className="h-3.5 w-3.5" />
              <span>{s.releases}</span>
            </a>
          </div>
        </div>
      </header>

      <main className="mx-auto flex max-w-6xl flex-col gap-16 px-4 py-10 sm:px-6 sm:py-14">
        {/* Hero */}
        <section id="overview" className="scroll-mt-20 space-y-5">
          <div className="inline-flex">
            <span
              className="rounded-full border px-3 py-1 font-mono text-xs font-semibold"
              style={{
                backgroundColor: "var(--selection)",
                borderColor: "color-mix(in srgb, var(--primary) 30%, transparent)",
                color: "var(--primary)",
              }}
            >
              {s.heroBadge}
            </span>
          </div>

          <h1 className="max-w-4xl text-3xl font-extrabold tracking-tight sm:text-5xl sm:leading-[1.12]">
            {s.heroTitle}
          </h1>

          <p className="max-w-3xl text-base leading-relaxed sm:text-lg" style={{ color: "var(--fg-muted)" }}>
            {s.heroSubtitle}
          </p>

          <div className="flex flex-wrap items-center gap-3 pt-1">
            <a
              href={LATEST_RELEASE_URL}
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-2 rounded-xl px-5 py-2.5 text-sm font-semibold shadow-sm transition hover:opacity-90"
              style={{ backgroundColor: "var(--primary)", color: "var(--primary-fg)" }}
            >
              <Download className="h-4 w-4" />
              <span>{s.heroCta}</span>
            </a>
            <a
              href={REPO_URL}
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-2 rounded-xl border px-5 py-2.5 text-sm font-semibold transition hover:opacity-80"
              style={{ backgroundColor: "var(--card)", borderColor: "var(--border)" }}
            >
              <Github className="h-4 w-4" />
              <span>{s.heroGithub}</span>
            </a>
            <a
              href="#demo"
              className="inline-flex items-center gap-2 rounded-xl px-4 py-2.5 text-sm font-semibold transition hover:opacity-80"
              style={{ color: "var(--fg-muted)" }}
            >
              <Play className="h-4 w-4" />
              <span>{s.heroDemoBtn}</span>
            </a>
          </div>

          {/* Clone / Quick Copy Row */}
          <div
            className="flex flex-wrap items-center gap-3 rounded-xl border px-4 py-2.5"
            style={{ backgroundColor: "var(--card)", borderColor: "var(--border)" }}
          >
            <Terminal className="h-4 w-4 shrink-0" style={{ color: "var(--primary)" }} />
            <code className="min-w-0 flex-1 overflow-x-auto text-xs sm:text-sm">$ {s.heroQuickCmd}</code>
            <button
              type="button"
              onClick={() => copyText(s.heroQuickCmd)}
              className="inline-flex cursor-pointer items-center gap-1.5 rounded-lg border px-2.5 py-1 text-xs font-medium transition hover:opacity-80"
              style={{ backgroundColor: "var(--bg)", borderColor: "var(--border)" }}
            >
              <Copy className="h-3.5 w-3.5" />
              <span>{s.copy}</span>
            </button>
          </div>

          <p className="text-xs" style={{ color: "var(--fg-muted)" }}>
            {s.platformsStrip}
          </p>
        </section>

        {/* Live Demo */}
        <section id="demo" className="scroll-mt-20 space-y-4">
          <div className="space-y-1">
            <h2 className="text-2xl font-bold tracking-tight">{s.demoTitle}</h2>
            <p className="text-sm" style={{ color: "var(--fg-muted)" }}>
              {s.demoSubtitle}
            </p>
          </div>
          <LiveDemo lang={lang} themeId={themeId} onThemeChange={setThemeId} onNotify={showToast} />
        </section>

        {/* Features Grid */}
        <section id="features" className="scroll-mt-20 space-y-5">
          <div className="space-y-1">
            <h2 className="text-2xl font-bold tracking-tight">{s.featuresTitle}</h2>
            <p className="text-sm" style={{ color: "var(--fg-muted)" }}>
              {s.featuresSubtitle}
            </p>
          </div>
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {getFeatures(lang).map((fc) => (
              <div
                key={fc.title}
                className="flex flex-col gap-2.5 rounded-2xl border p-5 shadow-xs"
                style={{ backgroundColor: "var(--card)", borderColor: "var(--border)" }}
              >
                <div>
                  <span
                    className="rounded-md px-2 py-0.5 font-mono text-[11px] font-semibold"
                    style={{ backgroundColor: "var(--selection)", color: "var(--primary)" }}
                  >
                    {fc.badge}
                  </span>
                </div>
                <h3 className="text-base font-bold">{fc.title}</h3>
                <p className="text-sm leading-relaxed" style={{ color: "var(--fg-muted)" }}>
                  {fc.body}
                </p>
              </div>
            ))}
          </div>
        </section>

        {/* Install Tabs */}
        <section id="install" className="scroll-mt-20 space-y-5">
          <div className="space-y-1">
            <h2 className="text-2xl font-bold tracking-tight">{s.installTitle}</h2>
            <p className="text-sm" style={{ color: "var(--fg-muted)" }}>
              {s.installSubtitle}
            </p>
          </div>

          <div
            className="rounded-2xl border p-5 shadow-xs"
            style={{ backgroundColor: "var(--card)", borderColor: "var(--border)" }}
          >
            <div className="mb-4 flex flex-wrap gap-1.5 border-b pb-3" style={{ borderColor: "var(--border)" }}>
              {guides.map((g) => {
                const active = g.id === activeGuide.id;
                return (
                  <button
                    key={g.id}
                    type="button"
                    onClick={() => setInstallTab(g.id)}
                    className="cursor-pointer rounded-lg px-3 py-1.5 text-xs font-semibold transition"
                    style={
                      active
                        ? { backgroundColor: "var(--selection)", color: "var(--primary)" }
                        : { color: "var(--fg-muted)" }
                    }
                  >
                    {g.tab}
                  </button>
                );
              })}
            </div>

            <div className="space-y-4">
              <div>
                <h3 className="text-lg font-bold">{activeGuide.title}</h3>
                <p className="text-sm" style={{ color: "var(--fg-muted)" }}>
                  {activeGuide.subtitle}
                </p>
              </div>

              <div
                className="space-y-2 rounded-xl border p-3.5"
                style={{ backgroundColor: "var(--bg)", borderColor: "var(--border)" }}
              >
                {activeGuide.assets.map((a) => (
                  <div key={a.file} className="flex flex-wrap items-baseline justify-between gap-2 text-xs">
                    <code className="font-semibold" style={{ color: "var(--primary)" }}>
                      {a.file}
                    </code>
                    <span style={{ color: "var(--fg-muted)" }}>{a.desc}</span>
                  </div>
                ))}
              </div>

              <div
                className="flex flex-wrap items-center gap-3 rounded-xl border px-3.5 py-2.5"
                style={{ backgroundColor: "var(--muted)", borderColor: "var(--border)" }}
              >
                <Terminal className="h-4 w-4 shrink-0" style={{ color: "var(--primary)" }} />
                <code className="min-w-0 flex-1 overflow-x-auto text-xs">{activeGuide.command}</code>
                <button
                  type="button"
                  onClick={() => copyText(activeGuide.command)}
                  className="inline-flex cursor-pointer items-center gap-1.5 rounded-lg border px-2.5 py-1 text-xs font-medium transition hover:opacity-80"
                  style={{ backgroundColor: "var(--card)", borderColor: "var(--border)" }}
                >
                  <Copy className="h-3.5 w-3.5" />
                  <span>{s.copy}</span>
                </button>
              </div>

              <div className="flex flex-wrap gap-2.5">
                <a
                  href={activeGuide.assetUrl}
                  target="_blank"
                  rel="noreferrer"
                  className="inline-flex items-center gap-1.5 rounded-lg px-4 py-2 text-xs font-semibold transition hover:opacity-90"
                  style={{ backgroundColor: "var(--primary)", color: "var(--primary-fg)" }}
                >
                  <Download className="h-3.5 w-3.5" />
                  <span>{activeGuide.cta}</span>
                </a>
                <a
                  href={RELEASES_URL}
                  target="_blank"
                  rel="noreferrer"
                  className="inline-flex items-center gap-1.5 rounded-lg border px-4 py-2 text-xs font-semibold transition hover:opacity-80"
                  style={{ backgroundColor: "var(--bg)", borderColor: "var(--border)" }}
                >
                  <ExternalLink className="h-3.5 w-3.5" />
                  <span>{s.openReleases}</span>
                </a>
              </div>
            </div>
          </div>
        </section>

        {/* CLI & Architecture */}
        <section id="docs" className="scroll-mt-20 space-y-6">
          <div className="space-y-1">
            <h2 className="text-2xl font-bold tracking-tight">{s.cliTitle}</h2>
            <p className="text-sm" style={{ color: "var(--fg-muted)" }}>
              {s.cliSubtitle}
            </p>
          </div>

          <div className="grid gap-3 md:grid-cols-2">
            {getCLIExamples(lang).map((ex) => (
              <div
                key={ex.title}
                className="flex flex-col gap-2 rounded-xl border p-4"
                style={{ backgroundColor: "var(--card)", borderColor: "var(--border)" }}
              >
                <div className="text-xs font-semibold">{ex.title}</div>
                <div
                  className="flex items-center gap-2 rounded-lg border px-3 py-2"
                  style={{ backgroundColor: "var(--bg)", borderColor: "var(--border)" }}
                >
                  <code className="min-w-0 flex-1 overflow-x-auto text-xs" style={{ color: "var(--primary)" }}>
                    {ex.command}
                  </code>
                  <button
                    type="button"
                    onClick={() => copyText(ex.command)}
                    aria-label={s.copy}
                    className="inline-flex h-7 w-7 shrink-0 cursor-pointer items-center justify-center rounded border transition hover:opacity-80"
                    style={{ backgroundColor: "var(--card)", borderColor: "var(--border)" }}
                  >
                    <Copy className="h-3.5 w-3.5" />
                  </button>
                </div>
              </div>
            ))}
          </div>

          <div className="space-y-3 pt-2">
            <div>
              <h3 className="text-xl font-bold tracking-tight">{s.modulesTitle}</h3>
              <p className="text-sm" style={{ color: "var(--fg-muted)" }}>
                {s.modulesSubtitle}
              </p>
            </div>
            <div
              className="divide-y rounded-xl border"
              style={{ backgroundColor: "var(--card)", borderColor: "var(--border)" }}
            >
              {getModules(lang).map((mod) => (
                <div
                  key={mod.pkg}
                  className="grid gap-1 px-4 py-3 sm:grid-cols-[200px_1fr] sm:items-center sm:gap-4"
                  style={{ borderColor: "var(--border)" }}
                >
                  <code className="text-xs font-semibold" style={{ color: "var(--primary)" }}>
                    {mod.pkg}
                  </code>
                  <span className="text-xs sm:text-sm" style={{ color: "var(--fg-muted)" }}>
                    {mod.role}
                  </span>
                </div>
              ))}
            </div>
          </div>
        </section>

        {/* Footer */}
        <footer
          className="flex flex-wrap items-center justify-between gap-4 border-t pt-6 pb-4"
          style={{ borderColor: "var(--border)" }}
        >
          <div className="flex items-center gap-3">
            <img
              src={isDark ? "./app-icon-dark.svg" : "./app-icon-light.svg"}
              alt="VivaZipline"
              className="h-8 w-8 rounded-lg"
            />
            <div>
              <div className="text-sm font-bold">{s.footerTagline}</div>
              <div className="text-xs" style={{ color: "var(--fg-muted)" }}>
                {s.footerBuilt}
              </div>
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-4 text-xs font-medium" style={{ color: "var(--fg-muted)" }}>
            <a href={REPO_URL} target="_blank" rel="noreferrer" className="hover:underline">
              GitHub
            </a>
            <a href={RELEASES_URL} target="_blank" rel="noreferrer" className="hover:underline">
              {s.releases}
            </a>
            <a href={VIVA_URL} target="_blank" rel="noreferrer" className="hover:underline">
              Viva UI
            </a>
            <a href={ZIPLINE_URL} target="_blank" rel="noreferrer" className="hover:underline">
              Zipline
            </a>
            <a href={LICENSE_URL} target="_blank" rel="noreferrer" className="hover:underline">
              {s.license}
            </a>
            <a href={ISSUES_URL} target="_blank" rel="noreferrer" className="hover:underline">
              {s.issues}
            </a>
          </div>
        </footer>
      </main>

      {/* Toast */}
      {toast && (
        <div
          className="fixed right-5 bottom-5 z-50 flex items-center gap-2.5 rounded-xl border px-4 py-3 shadow-lg"
          style={{ backgroundColor: "var(--card)", borderColor: "var(--border)" }}
        >
          <Check className="h-4 w-4 shrink-0" style={{ color: "var(--success)" }} />
          <div>
            <div className="text-xs font-bold">{toast.title}</div>
            {toast.sub && (
              <div className="font-mono text-[11px]" style={{ color: "var(--fg-muted)" }}>
                {toast.sub}
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
