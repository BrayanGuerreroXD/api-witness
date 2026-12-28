import type { LucideIcon } from "lucide-react";

interface Props {
  icon: LucideIcon;
  title: string;
  text: string;
  /** The next step the person can take (DK-8). */
  action?: { label: string; run: () => void };
}

export function EmptyState({ icon: Icon, title, text, action }: Props) {
  return (
    <div className="flex h-full flex-col items-center justify-center gap-2 p-6 text-center">
      <Icon aria-hidden="true" size={28} className="text-muted" />
      <h2 className="font-semibold text-lg">{title}</h2>
      <p className="max-w-sm text-muted">{text}</p>
      {action && (
        <button type="button" className="btn mt-2" onClick={action.run}>
          {action.label}
        </button>
      )}
    </div>
  );
}
