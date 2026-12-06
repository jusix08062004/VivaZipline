import { useEffect, useState } from "react";
import { Github, Menu, Moon, Sun, X } from "lucide-react";
import { NAV_COPY, REPO_URL, type Lang, type RouteName } from "./content/siteData";
import { ChangelogPage } from "./pages/ChangelogPage";
import { ComparePage } from "./pages/ComparePage";
import { DocsPage } from "./pages/DocsPage";
import { DownloadPage } from "./pages/DownloadPage";
import { LandingPage } from "./pages/LandingPage";

function parseHash(): { route: RouteName; slug: string } {
  const raw = window.location.hash.replace(/^#\/?/, "").trim();
  const [head, rest] = raw.split("/", 2);
  switch (head) {
    case "download":
      return { route: "download", slug: "" };
    case "changelog":
      return { route: "changelog", slug: "" };
    case "compare":
      return { route: "compare", slug: "" };
    case "docs":
      return { route: "docs", slug: rest || "getting-started" };
    default:
      return { route: "home", slug: "" };
  }
}

export function App() {
  const [lang, setLang] = useState<Lang>("en");
  const [dark, setDark] = useState<boolean>(false);
  const [mobileMenu, setMobileMenu] = useState<boolean>(false);
  const [{ route, slug }, setLocation] = useState(parseHash);

  const nav = NAV_COPY[lang];

  useEffect(() => {
    document.documentElement.classList.toggle("dark", dark);
  }, [dark]);

  useEffect(() => {
    const onHash = () => setLocation(parseHash());
    window.addEventListener("hashchange", onHash);
    return () => window.removeEventListener("hashchange", onHash);
  }, []);

  const navigate = (nextRoute: RouteName, nextSlug?: string) => {
    const hash =
      nextRoute === "home"
        ? "#/"
        : nextRoute === "docs"
          ? `#/docs/${nextSlug || "getting-started"}`
          : `#/${nextRoute}`;
    window.location.hash = hash;
    setLocation({ route: nextRoute, slug: nextSlug || "" });
    setMobileMenu(false);
    window.scrollTo({ top: 0, behavior: "instant" });
  };

  return (
    <div
      className="flex min-h-screen flex-col"
      style={{ backgroundColor: "var(--color-fd-background)", color: "var(--color-fd-foreground)" }}
    >
      {/* Motty-exact Sticky Header */}
      <header
        className="sticky top-0 z-40 border-b backdrop-blur-md"
        style={{
          backgroundColor: "color-mix(in srgb, var(--color-fd-background) 85%, transparent)",
          borderColor: "var(--color-fd-border)",
        }}
      >
        <div className="mx-auto flex h-14 max-w-6xl items-center justify-between gap-4 px-4">
          <div className="flex items-center gap-6">
            <button
              type="button"
              onClick={() => navigate("home")}
              className="flex cursor-pointer items-center gap-2 text-base font-semibold tracking-tight"
            >
              <img src="./app-icon-light.svg" alt="VivaZipline" className="h-6 w-6 dark:hidden" />
              <img src="./app-icon-dark.svg" alt="VivaZipline" className="hidden h-6 w-6 dark:block" />
              <span>VivaZipline</span>
            </button>

            <nav className="hidden items-center gap-5 text-sm md:flex">
              {(
                [
                  ["docs", nav.docs],
                  ["download", nav.download],
                  ["changelog", nav.changelog],
                  ["compare", nav.compare],
                ] as [RouteName, string][]
              ).map(([r, label]) => (
                <button
                  key={r}
                  type="button"
                  onClick={() => navigate(r)}
                  className="cursor-pointer transition-colors hover:opacity-100"
                  style={{
                    color: route === r ? "var(--color-fd-foreground)" : "var(--color-fd-muted-foreground)",
                    fontWeight: route === r ? 600 : 400,
                  }}
                >
                  {label}
                </button>
              ))}
            </nav>
          </div>

          <div className="flex items-center gap-2">
            <div
              className="inline-flex rounded-lg border p-0.5 text-xs"
              style={{ backgroundColor: "var(--color-fd-card)", borderColor: "var(--color-fd-border)" }}
            >
              {(["en", "ru"] as Lang[]).map((code) => (
                <button
                  key={code}
                  type="button"
                  onClick={() => setLang(code)}
                  className="cursor-pointer rounded-md px-2 py-1 font-medium uppercase transition-colors"
                  style={
                    lang === code
                      ? { backgroundColor: "var(--color-fd-primary)", color: "var(--color-fd-primary-foreground)" }
                      : { color: "var(--color-fd-muted-foreground)" }
                  }
                >
                  {code}
                </button>
              ))}
            </div>

            <button
              type="button"
              onClick={() => setDark((d) => !d)}
              aria-label={nav.theme}
              className="inline-flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg border transition-colors"
              style={{
                backgroundColor: "var(--color-fd-card)",
                borderColor: "var(--color-fd-border)",
              }}
            >
              {dark ? <Sun className="size-4" /> : <Moon className="size-4" />}
            </button>

            <a
              href={REPO_URL}
              target="_blank"
              rel="noreferrer"
              aria-label={nav.github}
              className="inline-flex h-8 w-8 items-center justify-center rounded-lg border transition-colors"
              style={{
                backgroundColor: "var(--color-fd-card)",
                borderColor: "var(--color-fd-border)",
              }}
            >
              <Github className="size-4" />
            </a>

            <button
              type="button"
              onClick={() => setMobileMenu((m) => !m)}
              aria-label="Menu"
              className="inline-flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg border md:hidden"
              style={{
                backgroundColor: "var(--color-fd-card)",
                borderColor: "var(--color-fd-border)",
              }}
            >
              {mobileMenu ? <X className="size-4" /> : <Menu className="size-4" />}
            </button>
          </div>
        </div>

        {mobileMenu && (
          <div
            className="flex flex-col gap-1 border-t px-4 py-3 md:hidden"
            style={{ backgroundColor: "var(--color-fd-background)", borderColor: "var(--color-fd-border)" }}
          >
            {(
              [
                ["docs", nav.docs],
                ["download", nav.download],
                ["changelog", nav.changelog],
                ["compare", nav.compare],
              ] as [RouteName, string][]
            ).map(([r, label]) => (
              <button
                key={r}
                type="button"
                onClick={() => navigate(r)}
                className="cursor-pointer rounded-lg px-3 py-2 text-left text-sm font-medium"
                style={{
                  backgroundColor: route === r ? "var(--color-fd-muted)" : "transparent",
                }}
              >
                {label}
              </button>
            ))}
          </div>
        )}
      </header>

      {route === "home" && <LandingPage lang={lang} dark={dark} onNavigate={navigate} />}
      {route === "download" && <DownloadPage lang={lang} onNavigate={navigate} />}
      {route === "changelog" && <ChangelogPage lang={lang} />}
      {route === "compare" && <ComparePage lang={lang} />}
      {route === "docs" && (
        <DocsPage lang={lang} slug={slug} onSelectSlug={(nextSlug) => navigate("docs", nextSlug)} />
      )}
    </div>
  );
}
