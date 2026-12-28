import { X } from "lucide-react";
import { type ReactNode, useEffect, useRef, useState } from "react";
import { messages } from "../messages";

interface Props {
  title: string;
  onClose: () => void;
  children: ReactNode;
  /** A side sheet instead of a centred box. */
  side?: boolean;
  wide?: boolean;
}

/** A modal dialog: focus stays inside and Escape closes it. */
export function Dialog({ title, onClose, children, side, wide }: Props) {
  const dialog = useRef<HTMLDialogElement>(null);

  // Read while rendering, before the dialog takes the focus.
  const [opener] = useState(() => document.activeElement);

  useEffect(() => {
    const element = dialog.current;
    if (!element) return;
    // showModal traps focus and handles Escape; jsdom does not have it.
    if (!element.open) {
      if (element.showModal) element.showModal();
      else element.setAttribute("open", "");
    }
    // A removed dialog leaves the focus nowhere, so it goes back to the opener.
    // Later, because React also runs cleanups of a dialog that stays.
    return () => {
      queueMicrotask(() => {
        if (element.isConnected || !(opener instanceof HTMLElement)) return;
        if (opener.isConnected) opener.focus();
      });
    };
  }, [opener]);

  const shape = side
    ? "m-0 ml-auto h-full max-h-full w-[28rem] max-w-full border-l"
    : `m-auto max-h-[90vh] rounded border ${wide ? "w-[56rem]" : "w-[32rem]"} max-w-[95vw]`;
  return (
    <dialog
      ref={dialog}
      aria-label={title}
      onClose={onClose}
      className={`flex flex-col border-control bg-surface text-ink backdrop:bg-black/40 ${shape}`}
    >
      <header className="flex items-center justify-between border-line border-b bg-raised px-3 py-2">
        <h2 className="font-semibold">{title}</h2>
        <button type="button" className="btn" onClick={onClose}>
          <X aria-hidden="true" size={13} />
          {messages.common.close}
        </button>
      </header>
      <div className="relative flex min-h-0 flex-col gap-3 overflow-auto p-3">{children}</div>
    </dialog>
  );
}
