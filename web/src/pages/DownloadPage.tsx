import { Globe, Laptop, Monitor, Smartphone, Terminal } from "lucide-react";
import { APP_VERSION, DOWNLOAD_GROUPS, RELEASES_URL, type Lang, type RouteName } from "../content/siteData";

function GroupIcon({ id }: { id: (typeof DOWNLOAD_GROUPS)[number]["id"] }) {
  const cls = "size-5";
  switch (id) {
    case "windows":
      return <Monitor className={cls} />;
    case "macos":
      return <Laptop className={cls} />;
    case "linux":
      return <Terminal className={cls} />;
    case "android":
      return <Smartphone className={cls} />;
    default:
      return <Globe className={cls} />;
  }
}

export function DownloadPage({
  lang,
  onNavigate,
}: {
  lang: Lang;
  onNavigate: (route: RouteName, slug?: string) => void;
}) {
  const ru = lang === "ru";
  const dlBase = `${RELEASES_URL}/download/v${APP_VERSION}`;

  return (
    <main className="mx-auto w-full max-w-5xl flex-1 px-4 pt-12 pb-16">
      <h1 className="text-3xl font-semibold tracking-tight sm:text-4xl">
        {ru ? "Скачать VivaZipline" : "Download VivaZipline"}
      </h1>
      <p className="mt-2 text-sm" style={{ color: "var(--color-fd-muted-foreground)" }}>
        {ru
          ? `Установщики, портативные архивы, раздельные APK и браузерные расширения для v${APP_VERSION}.`
          : `Installers, portable archives, split Android APKs and browser extensions for v${APP_VERSION}.`}
      </p>

      <div className="mt-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {DOWNLOAD_GROUPS.map((group) => (
          <section
            key={group.id}
            className="rounded-2xl border p-5"
            style={{ backgroundColor: "var(--color-fd-card)", borderColor: "var(--color-fd-border)" }}
          >
            <h2 className="flex items-center gap-3 font-medium">
              <span
                className="grid size-9 shrink-0 place-items-center rounded-lg border"
                style={{
                  backgroundColor: "var(--color-fd-background)",
                  borderColor: "var(--color-fd-border)",
                  color: "var(--color-fd-primary)",
                }}
              >
                <GroupIcon id={group.id} />
              </span>
              {ru ? group.titleRu : group.titleEn}
            </h2>

            <ul className="mt-3 space-y-0.5">
              {group.files.map((file) => (
                <li key={file.key}>
                  <a
                    href={`${dlBase}/${file.key}`}
                    className="-mx-2 flex items-center gap-2.5 rounded-lg px-2 py-2 text-sm transition-colors hover:bg-black/5 dark:hover:bg-white/5"
                  >
                    <span
                      className="rounded-md border px-1.5 py-1 font-mono text-[11px] leading-none"
                      style={{
                        backgroundColor: "var(--color-fd-background)",
                        borderColor: "var(--color-fd-border)",
                      }}
                    >
                      {file.ext}
                    </span>
                    <span className="min-w-0 flex-1 truncate">{ru ? file.labelRu : file.labelEn}</span>
                    <span
                      className="w-[92px] shrink-0 text-right text-[11px]"
                      style={{ color: "var(--color-fd-muted-foreground)" }}
                    >
                      {ru ? file.archRu : file.archEn}
                    </span>
                  </a>
                </li>
              ))}
            </ul>
          </section>
        ))}
      </div>

      <p className="mt-6 text-sm" style={{ color: "var(--color-fd-muted-foreground)" }}>
        {ru
          ? "Windows требует Windows 10 или новее. Android APK подписаны постоянным релизным сертификатом v1+v2+v3."
          : "Windows packages require Windows 10 or later. Android APKs are signed with a permanent v1+v2+v3 release keystore."}
      </p>

      <p className="mt-6 text-sm" style={{ color: "var(--color-fd-muted-foreground)" }}>
        {ru ? "Все релизы, примечания и SHA256SUMS находятся на" : "Every release, note and checksum archive lives on"}{" "}
        <a href={RELEASES_URL} target="_blank" rel="noreferrer" className="underline underline-offset-4">
          GitHub Releases
        </a>
        {" · "}
        <button
          type="button"
          onClick={() => onNavigate("docs", "install")}
          className="cursor-pointer underline underline-offset-4"
        >
          {ru ? "Инструкция по установке" : "Installation notes"}
        </button>
      </p>
    </main>
  );
}
