import { type KeyboardEvent, useEffect, useId, useRef, useState } from "react";
import type { OperationSummary } from "../api/types";
import { messages } from "../messages";
import { useTextScale } from "../state/useTextScale";
import { Method } from "./Method";

/** Rows have one height, in rem, so that only the visible ones need to exist. */
const rowRem = 1.75;
const overscan = 8;

export type OperationRow = Pick<OperationSummary, "id" | "method" | "path"> & { gaps: number };

interface Props {
  operations: OperationRow[];
  selected?: string;
  onSelect: (id: string) => void;
}

/** A filterable, windowed list of operations driven by the keyboard. */
export function OperationList({ operations, selected, onSelect }: Props) {
  const [filter, setFilter] = useState("");
  const rowHeight = rowRem * 16 * useTextScale();
  const [top, setTop] = useState(0);
  const [height, setHeight] = useState(600);
  const list = useRef<HTMLDivElement>(null);
  const base = useId();

  const needle = filter.trim().toLowerCase();
  const shown = operations.filter((o) => `${o.method} ${o.path}`.toLowerCase().includes(needle));
  const active = shown.findIndex((o) => o.id === selected);
  const first = Math.max(0, Math.floor(top / rowHeight) - overscan);
  const last = Math.min(shown.length, Math.ceil((top + height) / rowHeight) + overscan);
  const indexes = Array.from({ length: Math.max(0, last - first) }, (_, i) => first + i);
  // The active row always exists, so that aria-activedescendant points at it.
  if (active >= 0 && (active < first || active >= last)) indexes.push(active);
  // One gap can affect several operations, so operations are counted, not gaps.
  const gaps = operations.filter((o) => o.gaps > 0).length;

  useEffect(() => {
    const element = list.current;
    if (!element) return;
    const measure = () => element.clientHeight && setHeight(element.clientHeight);
    measure();
    window.addEventListener("resize", measure);
    return () => window.removeEventListener("resize", measure);
  }, []);

  useEffect(() => {
    const element = list.current;
    if (!element || active < 0) return;
    const y = active * rowHeight;
    if (y < element.scrollTop) element.scrollTop = y;
    else if (y + rowHeight > element.scrollTop + element.clientHeight) {
      element.scrollTop = y + rowHeight - element.clientHeight;
    }
    setTop(element.scrollTop);
  }, [active, rowHeight]);

  const move = (event: KeyboardEvent) => {
    const page = Math.max(1, Math.floor(height / rowHeight) - 1);
    const next = {
      ArrowDown: active + 1,
      ArrowUp: active - 1,
      PageDown: active + page,
      PageUp: active - page,
      Home: 0,
      End: shown.length - 1,
    }[event.key];
    if (next === undefined) return;
    event.preventDefault();
    const row = shown[Math.min(shown.length - 1, Math.max(0, next))];
    if (row) onSelect(row.id);
  };

  return (
    <div className="flex min-h-0 flex-1 flex-col bg-sunken">
      <div className="border-line border-b p-2">
        <input
          type="search"
          value={filter}
          aria-label={messages.operations.filter}
          placeholder={messages.operations.filter}
          onChange={(event) => {
            setFilter(event.target.value);
            if (list.current) list.current.scrollTop = 0;
            setTop(0);
          }}
          onKeyDown={(event) => {
            if (event.key !== "ArrowDown") return;
            event.preventDefault();
            list.current?.focus();
            if (active < 0 && shown[0]) onSelect(shown[0].id);
          }}
          className="w-full rounded border border-control bg-surface px-2 py-1 placeholder:text-muted"
        />
        <p className="pt-1 text-muted text-xs">
          {messages.operations.total(shown.length, operations.length, gaps)}
        </p>
      </div>
      {shown.length === 0 && <p className="p-3 text-muted">{messages.operations.noMatch}</p>}
      <div
        ref={list}
        role="listbox"
        tabIndex={0}
        aria-label={messages.operations.list}
        aria-activedescendant={active >= 0 ? `${base}-${active}` : undefined}
        onKeyDown={move}
        onScroll={(event) => setTop(event.currentTarget.scrollTop)}
        className="min-h-0 flex-1 overflow-auto"
      >
        <div role="presentation" className="relative" style={{ height: shown.length * rowHeight }}>
          {indexes.map((index) => {
            const row = shown[index] as OperationRow;
            return (
              // biome-ignore lint/a11y/useKeyWithClickEvents: the listbox handles the keys.
              <div
                key={row.id}
                id={`${base}-${index}`}
                role="option"
                tabIndex={-1}
                aria-selected={index === active}
                aria-setsize={shown.length}
                aria-posinset={index + 1}
                onClick={() => onSelect(row.id)}
                style={{ top: index * rowHeight, height: rowHeight }}
                className="absolute flex w-full cursor-pointer items-center gap-2 px-2 hover:bg-hover aria-selected:bg-selected aria-selected:font-semibold"
                title={row.id}
              >
                <span className="w-11 shrink-0">
                  <Method method={row.method} />
                </span>
                <span className="truncate font-mono text-sm">{row.path}</span>
                {row.gaps > 0 && (
                  <span className="ml-auto whitespace-nowrap font-normal text-warning text-xs">
                    {messages.operations.gaps(row.gaps)}
                  </span>
                )}
              </div>
            );
          })}
        </div>
      </div>
    </div>
  );
}
