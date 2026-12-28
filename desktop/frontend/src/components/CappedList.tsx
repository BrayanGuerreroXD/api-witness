import { type ReactNode, useState } from "react";

/** How many items a long list shows before more are asked for. */
export const pageOfItems = 20;

interface Props<T> {
  items: T[];
  render: (item: T) => ReactNode;
  /** The text of the button, given how many are still hidden. */
  more: (hidden: number) => string;
  className?: string;
}

/** A list that renders a few items and more on request, so it stays fast. */
export function CappedList<T>({ items, render, more, className }: Props<T>) {
  const [shown, setShown] = useState(pageOfItems);
  const hidden = items.length - shown;
  return (
    <>
      <ul className={className}>{items.slice(0, shown).map(render)}</ul>
      {hidden > 0 && (
        <button
          type="button"
          className="btn self-start"
          onClick={() => setShown(shown + pageOfItems)}
        >
          {more(hidden)}
        </button>
      )}
    </>
  );
}
