import { useEffect, useState } from "react";

const scaleNow = () => {
  const size = Number.parseFloat(getComputedStyle(document.documentElement).fontSize);
  return size > 0 ? size / 16 : 1;
};

/**
 * How much larger the text is than by default, for what is measured in pixels,
 * such as the rows of a windowed list. Read again when the window changes.
 */
export function useTextScale(): number {
  const [scale, setScale] = useState(scaleNow);
  useEffect(() => {
    const measure = () => setScale(scaleNow());
    measure();
    window.addEventListener("resize", measure);
    return () => window.removeEventListener("resize", measure);
  }, []);
  return scale;
}
