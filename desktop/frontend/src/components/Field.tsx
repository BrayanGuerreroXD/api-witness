import type { ComponentProps, ReactNode } from "react";

const box = "rounded border border-control bg-surface px-2 py-1 font-mono text-sm";

/** A labelled control; the label wraps it, so it needs no id. */
export function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    // biome-ignore lint/a11y/noLabelWithoutControl: the control is the child.
    <label className="flex min-w-0 flex-col gap-1 text-sm">
      <span className="text-muted">{label}</span>
      {children}
    </label>
  );
}

export function TextInput({ className = "", ...props }: ComponentProps<"input">) {
  return (
    <input autoComplete="off" spellCheck={false} {...props} className={`${box} ${className}`} />
  );
}

export function TextArea({ className = "", ...props }: ComponentProps<"textarea">) {
  return <textarea spellCheck={false} {...props} className={`${box} ${className}`} />;
}

export function Select({ className = "", ...props }: ComponentProps<"select">) {
  return <select {...props} className={`${box} ${className}`} />;
}

export function Check(props: ComponentProps<"input"> & { label: string }) {
  const { label, ...input } = props;
  return (
    <label className="flex items-center gap-2 text-sm">
      <input type="checkbox" {...input} />
      {label}
    </label>
  );
}
