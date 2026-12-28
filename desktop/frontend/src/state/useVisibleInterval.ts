import { useEffect, useRef } from "react";

/**
 * Runs `tick` every `ms` while the window is visible, and at once when it
 * becomes visible again. A tick that is still running is not repeated.
 */
export function useVisibleInterval(tick: () => Promise<unknown>, ms = 1000): void {
  const latest = useRef(tick);
  latest.current = tick;

  useEffect(() => {
    let busy = false;
    const run = () => {
      if (busy || document.visibilityState === "hidden") return;
      busy = true;
      // A failed poll is tried again; the screens report their own errors.
      latest
        .current()
        .catch(() => {})
        .finally(() => {
          busy = false;
        });
    };
    const timer = setInterval(run, ms);
    document.addEventListener("visibilitychange", run);
    return () => {
      clearInterval(timer);
      document.removeEventListener("visibilitychange", run);
    };
  }, [ms]);
}
