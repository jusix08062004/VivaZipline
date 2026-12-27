import { useEffect, useState } from "react";
import { Download, Tag } from "lucide-react";
import { CHANGELOG_RELEASES, RELEASES_URL, type ChangelogRelease, type Lang } from "../content/siteData";

const RELEASES_API_URL = "https://api.github.com/repos/jusix08062004/VivaZipline/releases?per_page=30";

function isInternalChangelogLine(s: string): boolean {
  const low = s.toLowerCase();
  return (
    low.includes("agents.md") ||
    low.includes("manager.loop") ||
    low.includes("ci.yml") ||
    low.includes("release.yml") ||
    low.includes("shellexecutew") ||
    low.includes("gfx.") ||
    low.includes("ui.c")
  );
}

function parseReleaseNotes(body: string, name: string): { itemsEn: string[]; itemsRu: string[] } {
  const en: string[] = [];
  const ru: string[] = [];
  let mode: "none" | "en" | "ru" = "none";

  for (const raw of (body || "").split(/\r?\n/)) {
    const line = raw.trim();
    if (!line) continue;
    const low = line.toLowerCase();
    if (low.startsWith("## ") || low.startsWith("### ")) {
      if (low.includes("english")) {
        mode = "en";
        continue;
      }
      if (low.includes("русский") || low.includes("russian")) {
        mode = "ru";
        continue;
      }
      mode = "none";
      continue;
    }
    if (mode === "none") continue;
    let item = line.replace(/^[-*•]\s*/, "").trim();
    if (!item || isInternalChangelogLine(item) || item.toLowerCase().includes("full changelog")) continue;
    if (mode === "en") en.push(item);
    else ru.push(item);
  }

  if (en.length === 0 && ru.length === 0 && name && !name.startsWith("v")) {
    en.push(name);
    ru.push(name);
  }
  return {
    itemsEn: en.length > 0 ? en : ru,
    itemsRu: ru.length > 0 ? ru : en,
  };
}

export function ChangelogPage({ lang }: { lang: Lang }) {
  const ru = lang === "ru";
  const [releases, setReleases] = useState<ChangelogRelease[]>(CHANGELOG_RELEASES);
  const [activeVer, setActiveVer] = useState(CHANGELOG_RELEASES[0].version);

  useEffect(() => {
    let alive = true;
    fetch(RELEASES_API_URL, { headers: { Accept: "application/vnd.github+json" } })
      .then((res) => (res.ok ? res.json() : Promise.reject(new Error(`HTTP ${res.status}`))))
      .then((raw: Array<{ tag_name?: string; name?: string; published_at?: string; body?: string; draft?: boolean; prerelease?: boolean }>) => {
        if (!alive || !Array.isArray(raw)) return;
        const staticByVer = new Map(CHANGELOG_RELEASES.map((r) => [r.version, r]));
        const parsed: ChangelogRelease[] = [];
        for (const item of raw) {
          if (!item || item.draft || item.prerelease || !item.tag_name) continue;
          const ver = item.tag_name;
          const date = (item.published_at || "").slice(0, 10);
          const { itemsEn, itemsRu } = parseReleaseNotes(item.body || "", item.name || "");
          if (itemsEn.length === 0 && itemsRu.length === 0) {
            const fallback = staticByVer.get(ver);
            if (fallback) parsed.push(fallback);
            continue;
          }
          parsed.push({
            version: ver,
            date: date || staticByVer.get(ver)?.date || "",
            sections: [
              {
                headingEn: item.name && !item.name.startsWith("v") ? item.name : "Release Notes",
                headingRu: item.name && !item.name.startsWith("v") ? item.name : "Изменения в релизе",
                itemsEn,
                itemsRu,
              },
            ],
          });
        }
        if (parsed.length > 0) {
          setReleases(parsed);
          setActiveVer((prev) => (parsed.some((p) => p.version === prev) ? prev : parsed[0].version));
        }
      })
      .catch(() => {
        // Keep bundled fallback releases offline/rate-limited.
      });
    return () => {
      alive = false;
    };
  }, []);

  const activeRelease = releases.find((r) => r.version === activeVer) ?? releases[0];

  const jumpTo = (ver: string) => {
    setActiveVer(ver);
    const el = document.getElementById(`rel-${ver}`);
    el?.scrollIntoView({ behavior: "smooth", block: "start" });
  };

  return (
    <main className="mx-auto w-full max-w-6xl flex-1 px-4 pt-12 pb-20">
      <div className="changelog-shell">
        {/* Left Sticky Version List */}
        <aside className="changelog-sidebar changelog-sidebar-left">
          <div className="changelog-sidebar-title">
            <Tag className="size-4" style={{ color: "var(--color-fd-primary)" }} />
            <span>{ru ? "Версии" : "Releases"}</span>
          </div>
          <div className="changelog-version-list">
            {releases.map((rel) => (
              <button
                key={rel.version}
                type="button"
                onClick={() => jumpTo(rel.version)}
                className={`changelog-version-link ${rel.version === activeVer ? "is-active" : ""}`}
              >
                {rel.version}
              </button>
            ))}
          </div>
        </aside>

        {/* Center Releases Stream */}
        <div className="changelog-content">
          {releases.map((rel) => (
            <article key={rel.version} id={`rel-${rel.version}`} className="changelog-release">
              <div className="changelog-release-head">
                <div className="changelog-release-meta">
                  <span className="changelog-version-pill">
                    <Tag className="size-3.5" />
                    <span>{rel.version}</span>
                  </span>
                  <span className="changelog-release-date">{rel.date}</span>
                </div>
                <a
                  href={`${RELEASES_URL}/tag/${rel.version}`}
                  target="_blank"
                  rel="noreferrer"
                  className="changelog-download"
                >
                  <Download className="size-3.5" />
                  <span>{ru ? "Скачать" : "Download"}</span>
                </a>
              </div>

              <div className="changelog-markdown">
                {rel.sections.map((sec) => {
                  const secHeading = ru ? sec.headingRu : sec.headingEn;
                  const items = ru ? sec.itemsRu : sec.itemsEn;
                  return (
                    <section key={secHeading} id={`${rel.version}-${secHeading}`}>
                      <h3>{secHeading}</h3>
                      <ul>
                        {items.map((item) => (
                          <li key={item}>{item}</li>
                        ))}
                      </ul>
                    </section>
                  );
                })}
              </div>
            </article>
          ))}
        </div>

        {/* Right Sticky TOC */}
        <aside className="changelog-sidebar changelog-sidebar-right">
          <p className="changelog-toc-title">{activeRelease.version}</p>
          <p className="changelog-toc-subtitle">{ru ? "В этом релизе" : "In this release"}</p>
          <div className="changelog-toc-list">
            {activeRelease.sections.map((sec) => {
              const title = ru ? sec.headingRu : sec.headingEn;
              return (
                <button
                  key={title}
                  type="button"
                  onClick={() => {
                    document.getElementById(`${activeRelease.version}-${title}`)?.scrollIntoView({ behavior: "smooth" });
                  }}
                >
                  {title}
                </button>
              );
            })}
          </div>
        </aside>
      </div>
    </main>
  );
}
