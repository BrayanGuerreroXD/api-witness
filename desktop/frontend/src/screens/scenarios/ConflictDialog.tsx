import { Dialog } from "../../components/Dialog";
import { CodeView } from "../../components/LazyCodeView";
import { messages } from "../../messages";
import type { ScenarioEditor } from "./useScenarioEditor";

const m = messages.editor;

/** Both versions of a file that changed on disk; the person chooses (SC-11). */
export function ConflictDialog({ editor }: { editor: ScenarioEditor }) {
  const { theirs, text, textDirty, form } = editor;
  if (!theirs) return null;
  // JSON is valid YAML, so the form is shown as the text it stands for.
  const mine = textDirty ? (text ?? "") : JSON.stringify(form.value, null, 2);
  return (
    <Dialog title={m.conflictTitle} onClose={() => editor.setComparing(false)} wide>
      <div className="grid grid-cols-2 gap-2">
        {(
          [
            [m.onDisk, theirs.yaml],
            [m.yours, mine],
          ] as const
        ).map(([title, value]) => (
          <section key={title} aria-label={title} className="flex min-w-0 flex-col gap-1">
            <h3 className="heading">{title}</h3>
            <div className="h-80 overflow-auto">
              <CodeView text={value} label={title} language="yaml" />
            </div>
          </section>
        ))}
      </div>
      <div className="flex gap-2">
        <button type="button" className="btn" onClick={() => editor.adopt(theirs)}>
          {m.useDisk}
        </button>
        <button type="button" className="btn btn-primary" onClick={() => editor.save(theirs)}>
          {m.overwrite}
        </button>
      </div>
    </Dialog>
  );
}
