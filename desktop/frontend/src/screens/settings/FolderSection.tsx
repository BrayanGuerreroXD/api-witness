import { useState } from "react";
import type { ApiClient } from "../../api/client";
import type { ScenarioFolder } from "../../api/types";
import { Field, TextInput } from "../../components/Field";
import { messages } from "../../messages";

const m = messages.settings;

interface Props {
  client: ApiClient;
  projectId: string;
  folder: ScenarioFolder;
  run: (work: Promise<unknown>) => void;
}

/** The scenario folder, why it was chosen, and how to change it (SC-8, SC-10). */
export function FolderSection({ client, projectId, folder, run }: Props) {
  const [dir, setDir] = useState("");
  const [existing, setExisting] = useState("");
  const needsChoice = folder.files > 0;
  return (
    <section aria-label={m.folder} className="flex flex-col gap-2">
      <h2 className="heading">{m.folder}</h2>
      <p className="break-all font-mono text-sm">{folder.dir}</p>
      <p className="text-muted text-sm">
        {m.chosenBy[folder.source] ?? folder.source} · {m.files(folder.files)}
      </p>
      <div className="flex flex-wrap items-end gap-2">
        <Field label={m.newFolder}>
          <TextInput value={dir} onChange={(e) => setDir(e.target.value)} className="w-96" />
        </Field>
        <button
          type="button"
          className="btn"
          onClick={() => run(client.chooseFolder().then((path) => path && setDir(path)))}
        >
          {m.choose}
        </button>
      </div>
      {needsChoice && (
        <fieldset className="flex flex-col gap-1 text-sm">
          <legend className="text-muted">{m.existing}</legend>
          {(["move", "keep"] as const).map((value) => (
            <label key={value} className="flex items-center gap-2">
              <input
                type="radio"
                name="existing"
                checked={existing === value}
                onChange={() => setExisting(value)}
              />
              {m[value]}
            </label>
          ))}
        </fieldset>
      )}
      <button
        type="button"
        className="btn self-start"
        disabled={!dir.trim() || (needsChoice && !existing)}
        onClick={() =>
          run(client.setScenarioFolder(projectId, dir.trim(), existing).then(() => setDir("")))
        }
      >
        {m.changeFolder}
      </button>
    </section>
  );
}
