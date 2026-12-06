import { useState } from "react";
import { Check, Copy, Terminal } from "lucide-react";
import { DOC_SECTIONS, SHORTCUTS_LIST, type Lang } from "../content/siteData";

export function DocsPage({
  lang,
  slug,
  onSelectSlug,
}: {
  lang: Lang;
  slug: string;
  onSelectSlug: (s: string) => void;
}) {
  const ru = lang === "ru";
  const doc = DOC_SECTIONS.find((d) => d.slug === slug) ?? DOC_SECTIONS[0];
  const [copiedCode, setCopiedCode] = useState<string>("");

  const copySnippet = async (text: string) => {
    try {
      await navigator.clipboard.writeText(text);
    } catch {
      // ignore
    }
    setCopiedCode(text);
    window.setTimeout(() => setCopiedCode(""), 1800);
  };

  return (
    <main className="mx-auto w-full max-w-6xl flex-1 px-4 pt-10 pb-20">
      <div className="changelog-shell">
        {/* Left Sidebar Docs Navigation */}
        <aside className="changelog-sidebar changelog-sidebar-left">
          <div className="changelog-sidebar-title">
            <span>{ru ? "Документация" : "Documentation"}</span>
          </div>
          <div className="changelog-version-list">
            {DOC_SECTIONS.map((sec) => (
              <button
                key={sec.slug}
                type="button"
                onClick={() => onSelectSlug(sec.slug)}
                className={`changelog-version-link ${sec.slug === doc.slug ? "is-active" : ""}`}
              >
                {ru ? sec.titleRu : sec.titleEn}
              </button>
            ))}
          </div>
        </aside>

        {/* Center Doc Content */}
        <article className="changelog-content">
          <div className="mb-2 text-xs font-semibold uppercase tracking-wider" style={{ color: "var(--color-fd-primary)" }}>
            {ru ? doc.groupRu : doc.groupEn}
          </div>
          <h1 className="text-3xl font-semibold tracking-tight sm:text-4xl">{ru ? doc.titleRu : doc.titleEn}</h1>
          <p className="mt-3 text-base leading-relaxed" style={{ color: "var(--color-fd-muted-foreground)" }}>
            {ru ? doc.leadRu : doc.leadEn}
          </p>

          <div className="mt-8 space-y-8 border-t pt-8" style={{ borderColor: "var(--color-fd-border)" }}>
            {doc.blocks.map((blk) => (
              <section key={blk.id} id={`doc-${blk.id}`} className="space-y-3 scroll-mt-24">
                <h2 className="text-xl font-semibold tracking-tight">{ru ? blk.headingRu : blk.headingEn}</h2>
                <p className="text-sm leading-7 sm:text-[15px]" style={{ color: "var(--color-fd-muted-foreground)" }}>
                  {ru ? blk.bodyRu : blk.bodyEn}
                </p>

                {blk.code && (
                  <div
                    className="overflow-hidden rounded-xl border"
                    style={{ backgroundColor: "var(--color-fd-card)", borderColor: "var(--color-fd-border)" }}
                  >
                    <div
                      className="flex items-center justify-between border-b px-3.5 py-2 text-xs"
                      style={{ backgroundColor: "var(--color-fd-muted)", borderColor: "var(--color-fd-border)" }}
                    >
                      <span className="inline-flex items-center gap-1.5 font-mono" style={{ color: "var(--color-fd-muted-foreground)" }}>
                        <Terminal className="size-3.5" />
                        shell
                      </span>
                      <button
                        type="button"
                        onClick={() => copySnippet(blk.code!)}
                        className="inline-flex cursor-pointer items-center gap-1 rounded px-2 py-0.5 font-medium transition hover:opacity-80"
                        style={{ color: "var(--color-fd-foreground)" }}
                      >
                        {copiedCode === blk.code ? <Check className="size-3.5" /> : <Copy className="size-3.5" />}
                        <span>{copiedCode === blk.code ? (ru ? "Скопировано" : "Copied") : ru ? "Копировать" : "Copy"}</span>
                      </button>
                    </div>
                    <pre className="overflow-x-auto p-3.5 font-mono text-xs leading-relaxed">
                      <code>{blk.code}</code>
                    </pre>
                  </div>
                )}

                {doc.slug === "shortcuts" && (
                  <div
                    className="overflow-hidden rounded-xl border"
                    style={{ backgroundColor: "var(--color-fd-card)", borderColor: "var(--color-fd-border)" }}
                  >
                    <table className="w-full border-collapse text-left text-sm">
                      <tbody className="divide-y" style={{ borderColor: "var(--color-fd-border)" }}>
                        {SHORTCUTS_LIST.map((sc) => (
                          <tr key={sc.keys}>
                            <td className="px-4 py-2.5">
                              <kbd
                                className="rounded border px-2 py-0.5 text-xs font-medium"
                                style={{
                                  backgroundColor: "var(--color-fd-muted)",
                                  borderColor: "var(--color-fd-border)",
                                }}
                              >
                                {sc.keys}
                              </kbd>
                            </td>
                            <td className="px-4 py-2.5" style={{ color: "var(--color-fd-muted-foreground)" }}>
                              {ru ? sc.ru : sc.en}
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
              </section>
            ))}
          </div>
        </article>

        {/* Right Sticky TOC */}
        <aside className="changelog-sidebar changelog-sidebar-right">
          <p className="changelog-toc-title">{ru ? "На этой странице" : "On this page"}</p>
          <p className="changelog-toc-subtitle">{ru ? doc.titleRu : doc.titleEn}</p>
          <div className="changelog-toc-list">
            {doc.blocks.map((blk) => (
              <button
                key={blk.id}
                type="button"
                onClick={() => document.getElementById(`doc-${blk.id}`)?.scrollIntoView({ behavior: "smooth" })}
              >
                {ru ? blk.headingRu : blk.headingEn}
              </button>
            ))}
          </div>
        </aside>
      </div>
    </main>
  );
}
