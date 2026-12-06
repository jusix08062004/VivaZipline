import { useState } from "react";
import { Download, Tag } from "lucide-react";
import { CHANGELOG_RELEASES, RELEASES_URL, type Lang } from "../content/siteData";

export function ChangelogPage({ lang }: { lang: Lang }) {
  const ru = lang === "ru";
  const [activeVer, setActiveVer] = useState(CHANGELOG_RELEASES[0].version);

  const activeRelease = CHANGELOG_RELEASES.find((r) => r.version === activeVer) ?? CHANGELOG_RELEASES[0];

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
            {CHANGELOG_RELEASES.map((rel) => (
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
          {CHANGELOG_RELEASES.map((rel) => (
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
