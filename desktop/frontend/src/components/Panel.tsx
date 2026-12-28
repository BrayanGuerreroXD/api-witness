import { type KeyboardEvent, type PointerEvent, type ReactNode, useRef, useState } from "react";
import { messages } from "../messages";

interface Props {
  /** Names the region and its resize handle. */
  title: string;
  /** The edge of the window the panel sits on; the handle is on the other. */
  side: "left" | "right";
  initialWidth: number;
  minWidth?: number;
  maxWidth?: number;
  children: ReactNode;
}

const keyStep = 16;

/** A side column whose width the person changes by dragging or with arrows. */
export function Panel({
  title,
  side,
  initialWidth,
  minWidth = 180,
  maxWidth = 640,
  children,
}: Props) {
  const [width, setWidth] = useState(initialWidth);
  const drag = useRef<{ x: number; width: number } | null>(null);
  const clamp = (value: number) => Math.min(maxWidth, Math.max(minWidth, value));
  // Moving the handle away from the panel's own edge makes it wider.
  const direction = side === "left" ? 1 : -1;

  const onKeyDown = (event: KeyboardEvent) => {
    const next = {
      ArrowRight: clamp(width + keyStep * direction),
      ArrowLeft: clamp(width - keyStep * direction),
      Home: minWidth,
      End: maxWidth,
    }[event.key];
    if (next === undefined) return;
    event.preventDefault();
    setWidth(next);
  };

  const onPointerDown = (event: PointerEvent<HTMLElement>) => {
    drag.current = { x: event.clientX, width };
    event.currentTarget.setPointerCapture?.(event.pointerId);
    event.preventDefault();
  };

  const onPointerMove = (event: PointerEvent) => {
    if (!drag.current) return;
    setWidth(clamp(drag.current.width + (event.clientX - drag.current.x) * direction));
  };

  const handle = (
    // biome-ignore lint/a11y/useSemanticElements: a focusable separator is the resize pattern.
    <div
      role="separator"
      tabIndex={0}
      aria-label={messages.resize(title)}
      aria-orientation="vertical"
      aria-valuenow={width}
      aria-valuemin={minWidth}
      aria-valuemax={maxWidth}
      onKeyDown={onKeyDown}
      onPointerDown={onPointerDown}
      onPointerMove={onPointerMove}
      onPointerUp={() => {
        drag.current = null;
      }}
      className="w-1 shrink-0 @max-3xl:hidden cursor-col-resize touch-none border-line bg-sunken hover:bg-accent focus-visible:bg-accent data-[side=left]:border-r data-[side=right]:border-l"
      data-side={side}
    />
  );

  return (
    <>
      {side === "right" && handle}
      <section
        aria-label={title}
        style={{ width }}
        data-side={side}
        className="flex min-h-0 min-w-0 shrink-0 flex-col data-[side=left]:max-w-[30%] data-[side=right]:max-w-[max(260px,100%-580px)] @max-3xl:w-full! @max-3xl:max-w-full! @max-3xl:data-[side=left]:h-80"
      >
        {children}
      </section>
      {side === "left" && handle}
    </>
  );
}
