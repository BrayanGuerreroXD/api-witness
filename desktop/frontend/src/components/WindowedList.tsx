import { type KeyboardEvent, type ReactNode, useEffect, useRef, useState } from "react";
import { useTextScale } from "../state/useTextScale";

const overscan = 5;

interface Props<T> {
  label: string;
  items: T[];
  keyOf: (item: T) => string;
  current?: string;
  onSelect: (key: string) => void;
  /** The height of a row in rem, so that it grows with the text. */
  rowRem: number;
  children: (item: T) => ReactNode;
}

/**
 * A long list of buttons of which only the visible ones exist. One button takes
 * the Tab key and the arrows move between them.
 */
export function WindowedList<T>(props: Props<T>) {
  const { items, keyOf, current, onSelect } = props;
  const list = useRef<HTMLUListElement>(null);
  const [top, setTop] = useState(0);
  const [height, setHeight] = useState(600);
  /** Set by a key, so that the focus follows the selection. */
  const follow = useRef(false);
  const row = props.rowRem * 16 * useTextScale();

  const active = items.findIndex((item) => keyOf(item) === current);
  const first = Math.max(0, Math.floor(top / row) - overscan);
  const last = Math.min(items.length, Math.ceil((top + height) / row) + overscan);
  const indexes = Array.from({ length: Math.max(0, last - first) }, (_, i) => first + i);
  if (active >= 0 && (active < first || active >= last)) indexes.push(active);
  const tabbed = Math.max(0, active);

  useEffect(() => {
    const measure = () => list.current?.clientHeight && setHeight(list.current.clientHeight);
    measure();
    window.addEventListener("resize", measure);
    return () => window.removeEventListener("resize", measure);
  }, []);

  useEffect(() => {
    const element = list.current;
    if (!element || active < 0) return;
    const y = active * row;
    if (y < element.scrollTop) element.scrollTop = y;
    else if (y + row > element.scrollTop + element.clientHeight) {
      element.scrollTop = y + row - element.clientHeight;
    }
    setTop(element.scrollTop);
    if (follow.current) {
      follow.current = false;
      element.querySelector<HTMLButtonElement>("[aria-current]")?.focus();
    }
  }, [active, row]);

  const move = (event: KeyboardEvent) => {
    const page = Math.max(1, Math.floor(height / row) - 1);
    const next = {
      ArrowDown: tabbed + 1,
      ArrowUp: tabbed - 1,
      PageDown: tabbed + page,
      PageUp: tabbed - page,
      Home: 0,
      End: items.length - 1,
    }[event.key];
    if (next === undefined) return;
    event.preventDefault();
    const item = items[Math.min(items.length - 1, Math.max(0, next))];
    if (!item) return;
    follow.current = true;
    onSelect(keyOf(item));
  };

  return (
    <ul
      ref={list}
      aria-label={props.label}
      onKeyDown={move}
      onScroll={(event) => setTop(event.currentTarget.scrollTop)}
      className="min-h-0 flex-1 overflow-auto"
    >
      <li role="presentation" className="relative" style={{ height: items.length * row }}>
        <ul>
          {indexes.map((index) => {
            const item = items[index] as T;
            const key = keyOf(item);
            return (
              <li
                key={key}
                aria-setsize={items.length}
                aria-posinset={index + 1}
                className="absolute w-full"
                style={{ top: index * row, height: row }}
              >
                <button
                  type="button"
                  aria-current={key === current || undefined}
                  tabIndex={index === tabbed ? 0 : -1}
                  onClick={() => onSelect(key)}
                  className="flex h-full w-full flex-col items-start justify-center overflow-hidden border-line border-b px-3 text-left hover:bg-hover aria-[current]:bg-selected"
                >
                  {props.children(item)}
                </button>
              </li>
            );
          })}
        </ul>
      </li>
    </ul>
  );
}
