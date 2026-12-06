import type { Lang } from "../content/siteData";

export function ComparePage({ lang }: { lang: Lang }) {
  const ru = lang === "ru";

  const rows = ru
    ? [
        { k: "Рендеринг интерфейса", v: "Нативный GPU (Viva: D3D11 / Vulkan / Metal)", e: "Chromium / Electron / WebView", b: "Часть браузера" },
        { k: "Размер на диске", v: "~18 МБ", e: "120 – 350+ МБ", b: "Встроен" },
        { k: "Многопоточность HTTP/FTP", v: "До 32 динамических сегментов + докачка", e: "Да (16–32 потока)", b: "Обычно 1 поток" },
        { k: "BitTorrent + uTP + magnet:", v: "Встроен на чистом Go (без libtorrent)", e: "Редко или через сторонний движок", b: "Нет" },
        { k: "Видеопотоки HLS / DASH", v: "Анализ качества .m3u8 / .mpd + сборка", e: "Зависит от плагинов", b: "Нет" },
        { k: "Android-приложение", v: "Jetpack Compose Liquid Glass + внешний браузер + Split APK", e: "Отсутствует", b: "Только мобильный браузер" },
        { k: "Телеметрия / подписка", v: "0 телеметрии, MIT Open Source", e: "Часто проприетарно / реклама", b: "Зависит от браузера" },
      ]
    : [
        { k: "UI Rendering", v: "Native GPU (Viva: D3D11 / Vulkan / Metal)", e: "Chromium / Electron / WebView", b: "Browser tab UI" },
        { k: "Disk Footprint", v: "~18 MB binary", e: "120 – 350+ MB", b: "Bundled" },
        { k: "Segmented HTTP/FTP", v: "Up to 32 concurrent range threads", e: "Yes (16–32 threads)", b: "Typically single stream" },
        { k: "BitTorrent + uTP + magnet:", v: "Built-in pure Go (bencode + internal/utp)", e: "Rare or external C++ deps", b: "No" },
        { k: "HLS / DASH Probing", v: "Master .m3u8 & MPD variant picker", e: "Requires helper tools", b: "No" },
        { k: "Android App", v: "Compose Liquid Glass + Share intent + Split APKs", e: "Desktop only", b: "Mobile browser only" },
        { k: "Telemetry & License", v: "Zero telemetry · MIT Open Source", e: "Often commercial or ad-supported", b: "Varies by vendor" },
      ];

  return (
    <main className="mx-auto w-full max-w-5xl flex-1 px-4 pt-12 pb-16">
      <h1 className="text-3xl font-semibold tracking-tight sm:text-4xl">
        {ru ? "Почему VivaZipline" : "Compare VivaZipline"}
      </h1>
      <p className="mt-3 max-w-3xl text-base leading-relaxed" style={{ color: "var(--color-fd-muted-foreground)" }}>
        {ru
          ? "Наглядное сравнение архитектуры нативного Go + Viva GPU-клиента с Electron-загрузчиками и встроенным скачиванием браузера."
          : "How a pure-Go + Viva GPU architecture stacks up against Electron desktop downloaders and built-in browser managers."}
      </p>

      <div
        className="mt-8 overflow-x-auto rounded-2xl border"
        style={{ backgroundColor: "var(--card, var(--color-fd-card))", borderColor: "var(--color-fd-border)" }}
      >
        <table className="w-full border-collapse text-left text-sm">
          <thead>
            <tr className="border-b" style={{ borderColor: "var(--color-fd-border)", backgroundColor: "var(--color-fd-muted)" }}>
              <th className="px-4 py-3 font-semibold">{ru ? "Критерий" : "Capability"}</th>
              <th className="px-4 py-3 font-semibold" style={{ color: "var(--color-fd-primary)" }}>
                VivaZipline
              </th>
              <th className="px-4 py-3 font-medium" style={{ color: "var(--color-fd-muted-foreground)" }}>
                {ru ? "Electron-аналоги" : "Electron Managers"}
              </th>
              <th className="px-4 py-3 font-medium" style={{ color: "var(--color-fd-muted-foreground)" }}>
                {ru ? "Встроенный браузер" : "Browser Built-in"}
              </th>
            </tr>
          </thead>
          <tbody className="divide-y" style={{ borderColor: "var(--color-fd-border)" }}>
            {rows.map((r) => (
              <tr key={r.k}>
                <td className="px-4 py-3 font-medium">{r.k}</td>
                <td className="px-4 py-3 font-medium">{r.v}</td>
                <td className="px-4 py-3" style={{ color: "var(--color-fd-muted-foreground)" }}>
                  {r.e}
                </td>
                <td className="px-4 py-3" style={{ color: "var(--color-fd-muted-foreground)" }}>
                  {r.b}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </main>
  );
}
