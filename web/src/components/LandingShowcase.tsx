import { useEffect, useRef, type CSSProperties } from "react";
import type { Lang } from "../content/siteData";
import { AndroidAndExtensionsFrame, DesktopWorkspaceFrame } from "./AppFrames";
import styles from "./LandingShowcase.module.css";

const REVEALS = ["circle", "push", "push", "push"] as const;

export interface ShowcaseStep {
  title: string;
  body: string;
}

export function LandingShowcase({
  lang,
  dark,
  steps,
}: {
  lang: Lang;
  dark: boolean;
  steps: ShowcaseStep[];
}) {
  const sectionRef = useRef<HTMLElement>(null);
  const stageRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const section = sectionRef.current;
    const stage = stageRef.current;
    if (!section || !stage) return;
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;

    const stepEls = Array.from(section.querySelectorAll<HTMLElement>("[data-showcase-step]"));
    const captionEls = Array.from(section.querySelectorAll<HTMLElement>("[data-showcase-caption]"));
    let nav = 56;
    let frame = 0;

    const clamp = (value: number) => Math.min(1, Math.max(0, value));

    const measure = () => {
      const header = document.querySelector("header");
      nav = header ? header.getBoundingClientRect().height : 56;
      section.style.setProperty("--showcase-nav", `${nav}px`);
    };

    const update = () => {
      frame = 0;
      const top = section.getBoundingClientRect().top;
      const rise = top + window.scrollY - nav;
      const enter = rise > 0 ? clamp(1 - (top - nav) / rise) : 1;
      section.style.setProperty("--showcase-enter", enter.toFixed(4));

      const travel = section.offsetHeight - stage.offsetHeight;
      const story = travel > 0 ? clamp((nav - top) / travel) * stepEls.length : 0;
      let current = -1;
      for (let i = 0; i < stepEls.length; i++) {
        let t = clamp((story - i - 0.2) / 0.6);
        t = t * t * (3 - 2 * t);
        stepEls[i].style.setProperty("--showcase-t", t.toFixed(4));
        stepEls[i].toggleAttribute("data-on", t > 0);
        if (t >= 0.5) current = i;
      }
      for (let i = 0; i < captionEls.length; i++) {
        captionEls[i].toggleAttribute("data-current", i === current);
      }
    };

    const schedule = () => {
      if (!frame) frame = requestAnimationFrame(update);
    };
    const remeasure = () => {
      measure();
      schedule();
    };

    section.setAttribute("data-live", "");
    measure();
    update();
    window.addEventListener("scroll", schedule, { passive: true });
    window.addEventListener("resize", remeasure);
    window.addEventListener("load", remeasure);

    return () => {
      window.removeEventListener("scroll", schedule);
      window.removeEventListener("resize", remeasure);
      window.removeEventListener("load", remeasure);
      if (frame) cancelAnimationFrame(frame);
      section.removeAttribute("data-live");
    };
  }, []);

  const renderFrame = (index: number) => {
    switch (index) {
      case 0:
        return <DesktopWorkspaceFrame dark={dark} lang={lang} mode="list" />;
      case 1:
        return <DesktopWorkspaceFrame dark={dark} lang={lang} mode="inspector" />;
      case 2:
        return <DesktopWorkspaceFrame dark={dark} lang={lang} mode="torrents" />;
      default:
        return <AndroidAndExtensionsFrame dark={dark} lang={lang} />;
    }
  };

  return (
    <section
      ref={sectionRef}
      className={styles.section}
      style={{ "--showcase-steps": steps.length } as CSSProperties}
    >
      <div ref={stageRef} className={styles.stage}>
        <div className={styles.window}>
          <div className={styles.screen}>
            <div className="h-full w-full">
              <DesktopWorkspaceFrame dark={dark} lang={lang} mode="list" />
            </div>

            {steps.map((step, index) => {
              const reveal = REVEALS[index] ?? "push";
              return (
                <div
                  key={step.title}
                  className={styles.step}
                  data-showcase-step=""
                  data-reveal={reveal}
                  aria-hidden
                >
                  {reveal === "circle" ? (
                    <div className={`${styles.layer} ${styles.reveal}`}>{renderFrame(index)}</div>
                  ) : (
                    <>
                      <div className={`${styles.layer} ${styles.pushOld}`}>{renderFrame(index - 1)}</div>
                      <div className={`${styles.layer} ${styles.pushNew}`}>{renderFrame(index)}</div>
                    </>
                  )}
                </div>
              );
            })}
          </div>
        </div>

        <ol className={styles.captions} aria-live="polite">
          {steps.map((step) => (
            <li key={step.title} data-showcase-caption="">
              <strong>{step.title}</strong>
              <span>{step.body}</span>
            </li>
          ))}
        </ol>
      </div>
    </section>
  );
}
