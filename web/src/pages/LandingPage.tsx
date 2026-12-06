import { Film, Globe, Layers, ShieldCheck, Smartphone, Zap, type LucideIcon } from "lucide-react";
import { AndroidAndExtensionsFrame, DesktopWorkspaceFrame } from "../components/AppFrames";
import { LandingShowcase } from "../components/LandingShowcase";
import { LANDING_DATA, LICENSE_URL, type Lang, type RouteName } from "../content/siteData";

const FEATURE_ICONS: Record<(typeof LANDING_DATA.en.features)[number]["icon"], LucideIcon> = {
  zap: Zap,
  layers: Layers,
  film: Film,
  globe: Globe,
  smartphone: Smartphone,
  shield: ShieldCheck,
};

export function LandingPage({
  lang,
  dark,
  onNavigate,
}: {
  lang: Lang;
  dark: boolean;
  onNavigate: (route: RouteName, slug?: string) => void;
}) {
  const c = LANDING_DATA[lang];

  return (
    <main className="flex-1">
      {/* Motty Hero: centered pill badge + crisp H1 + balanced subtitle + 2 CTAs */}
      <section className="relative isolate overflow-hidden px-4 pt-16 pb-4 text-center">
        <span
          className="mb-6 inline-block rounded-full border px-3.5 py-1.5 text-sm font-medium"
          style={{
            backgroundColor: "var(--color-fd-secondary)",
            borderColor: "var(--color-fd-border)",
            color: "var(--color-fd-secondary-foreground)",
          }}
        >
          {c.badge}
        </span>
        <h1 className="mx-auto max-w-3xl text-4xl font-semibold tracking-tight text-balance sm:text-6xl">
          {c.title}
        </h1>
        <p
          className="mx-auto mt-5 max-w-4xl text-lg text-balance"
          style={{ color: "var(--color-fd-muted-foreground)" }}
        >
          {c.subtitle}
        </p>
        <div className="mt-8 flex flex-wrap items-center justify-center gap-3">
          <button
            type="button"
            onClick={() => onNavigate("docs", "getting-started")}
            className="cursor-pointer rounded-lg border px-6 py-2.5 text-sm font-medium transition-colors"
            style={{
              backgroundColor: "var(--color-fd-background)",
              borderColor: "var(--color-fd-border)",
              color: "var(--color-fd-foreground)",
            }}
          >
            {c.start}
          </button>
          <button
            type="button"
            onClick={() => onNavigate("download")}
            className="cursor-pointer rounded-lg px-6 py-2.5 text-sm font-medium transition-opacity hover:opacity-90"
            style={{
              backgroundColor: "var(--color-fd-primary)",
              color: "var(--color-fd-primary-foreground)",
            }}
          >
            {c.install}
          </button>
        </div>
      </section>

      {/* Motty Scroll-Pinned 3D Product Showcase */}
      <LandingShowcase lang={lang} steps={c.showcase} />

      {/* Motty 6-Card Glowing Features Grid */}
      <section className="relative isolate mx-auto max-w-5xl px-4 py-16">
        <div
          aria-hidden
          className="pointer-events-none absolute -top-16 left-1/2 -z-10 h-64 w-[40rem] max-w-full -translate-x-1/2 rounded-full opacity-15 blur-3xl"
          style={{ backgroundColor: "var(--color-fd-primary)" }}
        />
        <h2 className="mb-10 text-center text-2xl font-semibold tracking-tight">{c.featuresTitle}</h2>
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {c.features.map((f) => {
            const Icon = FEATURE_ICONS[f.icon];
            return (
              <div
                key={f.title}
                className="group rounded-2xl border p-5 shadow-[inset_0_1px_0_rgba(255,255,255,0.05)] transition-colors"
                style={{
                  backgroundColor: "var(--color-fd-card)",
                  borderColor: "var(--color-fd-border)",
                }}
              >
                <div
                  className="mb-4 flex size-10 items-center justify-center rounded-xl border"
                  style={{
                    backgroundColor: "color-mix(in srgb, var(--color-fd-primary) 12%, transparent)",
                    borderColor: "color-mix(in srgb, var(--color-fd-primary) 24%, transparent)",
                  }}
                >
                  <Icon className="size-5" style={{ color: "var(--color-fd-primary)" }} />
                </div>
                <h3 className="mb-1.5 font-medium">{f.title}</h3>
                <p className="text-sm leading-relaxed" style={{ color: "var(--color-fd-muted-foreground)" }}>
                  {f.body}
                </p>
              </div>
            );
          })}
        </div>
      </section>

      {/* Motty Alternating 1.7fr / 1fr Screen Walkthroughs */}
      <section className="mx-auto max-w-6xl px-4 py-16">
        <h2 className="mb-10 text-center text-2xl font-semibold tracking-tight">{c.screensTitle}</h2>
        <div className="grid gap-14">
          {c.screens.map((s, index) => (
            <div
              key={s.title}
              className={`grid items-center gap-8 lg:gap-12 ${
                index % 2 === 1 ? "lg:grid-cols-[1fr_1.7fr]" : "lg:grid-cols-[1.7fr_1fr]"
              }`}
            >
              <figure
                className={`overflow-hidden rounded-2xl border p-1.5 shadow-xl ${
                  index % 2 === 1 ? "lg:order-last" : ""
                }`}
                style={{
                  backgroundColor: "var(--color-fd-card)",
                  borderColor: "var(--color-fd-border)",
                }}
              >
                <div className="aspect-[16/10] w-full overflow-hidden rounded-xl">
                  {s.kind === "workspace" && <DesktopWorkspaceFrame dark={dark} lang={lang} mode="list" />}
                  {s.kind === "inspector" && <DesktopWorkspaceFrame dark={dark} lang={lang} mode="inspector" />}
                  {s.kind === "extensions" && <AndroidAndExtensionsFrame lang={lang} />}
                </div>
              </figure>
              <div className="lg:px-4">
                <h3 className="mb-2 text-xl font-semibold tracking-tight">{s.title}</h3>
                <p className="leading-relaxed" style={{ color: "var(--color-fd-muted-foreground)" }}>
                  {s.body}
                </p>
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* About Section */}
      <section className="mx-auto max-w-3xl px-4 py-16">
        <h2 className="mb-6 text-2xl font-semibold tracking-tight">{c.aboutTitle}</h2>
        <p className="text-lg leading-relaxed" style={{ color: "var(--color-fd-muted-foreground)" }}>
          {c.about}
        </p>
      </section>

      {/* FAQ Grid */}
      <section className="mx-auto max-w-5xl px-4 py-16">
        <h2 className="mb-10 text-center text-2xl font-semibold tracking-tight">{c.faqTitle}</h2>
        <div className="grid gap-4 sm:grid-cols-2">
          {c.faq.map((item) => (
            <div
              key={item.q}
              className="rounded-2xl border p-5"
              style={{ backgroundColor: "var(--color-fd-card)", borderColor: "var(--color-fd-border)" }}
            >
              <h3 className="mb-1.5 font-medium">{item.q}</h3>
              <p className="text-sm leading-relaxed" style={{ color: "var(--color-fd-muted-foreground)" }}>
                {item.a}
              </p>
            </div>
          ))}
        </div>
      </section>

      {/* Motty Minimal Footer */}
      <footer className="mx-auto max-w-5xl px-4 pb-14">
        <div
          className="flex flex-col items-center justify-between gap-3 border-t pt-8 text-sm sm:flex-row"
          style={{ borderColor: "var(--color-fd-border)", color: "var(--color-fd-muted-foreground)" }}
        >
          <p>
            {c.footer.copyright} · {c.footer.platforms}
          </p>
          <a
            href={LICENSE_URL}
            target="_blank"
            rel="noreferrer"
            className="transition-opacity hover:opacity-80"
          >
            {c.footer.license}
          </a>
        </div>
      </footer>
    </main>
  );
}
