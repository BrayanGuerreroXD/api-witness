import { useState } from "react";
import type { ApiClient } from "../../api/client";
import { type ApiError, toApiError } from "../../api/errors";
import type { ScenarioView } from "../../api/types";
import { Dialog } from "../../components/Dialog";
import { Check, Field, TextInput } from "../../components/Field";
import { ErrorState } from "../../components/States";
import { messages } from "../../messages";
import { useResource } from "../../state/useResource";

const m = messages.editor;

/** The most operations drawn at once; the filter finds the others. */
const most = 100;

interface Props {
  client: ApiClient;
  projectId: string;
  onCreated: (view: ScenarioView) => void;
  onClose: () => void;
}

/** Chooses the operations of a new scenario. */
export function NewScenarioDialog({ client, projectId, onCreated, onClose }: Props) {
  const operations = useResource(projectId, () => client.listOperations(projectId));
  const [name, setName] = useState("");
  const [filter, setFilter] = useState("");
  const [chosen, setChosen] = useState<string[]>([]);
  const [error, setError] = useState<ApiError>();
  const shown = (operations.data ?? []).filter((o) =>
    o.id.toLowerCase().includes(filter.toLowerCase()),
  );

  const create = () =>
    client
      .newScenario(projectId, name, chosen)
      .then(onCreated, (failure) => setError(toApiError(failure)));

  return (
    <Dialog title={m.newTitle} onClose={onClose}>
      <Field label={m.newName}>
        <TextInput value={name} onChange={(e) => setName(e.target.value)} />
      </Field>
      <fieldset className="flex flex-col gap-1">
        <legend className="heading">{m.newOperations}</legend>
        <TextInput
          type="search"
          aria-label={messages.operations.filter}
          placeholder={messages.operations.filter}
          value={filter}
          onChange={(e) => setFilter(e.target.value)}
        />
        <div className="flex max-h-60 flex-col overflow-auto">
          {shown.slice(0, most).map((o) => {
            const at = chosen.indexOf(o.id);
            return (
              <Check
                key={o.id}
                label={at < 0 ? o.id : `${o.id} (${at + 1})`}
                checked={at >= 0}
                onChange={(e) =>
                  setChosen(
                    e.target.checked ? [...chosen, o.id] : chosen.filter((id) => id !== o.id),
                  )
                }
              />
            );
          })}
        </div>
        {shown.length > most && <p className="text-muted text-sm">{m.more(most, shown.length)}</p>}
      </fieldset>
      {error && <ErrorState error={error} inline />}
      <button
        type="button"
        className="btn btn-primary self-start"
        disabled={!name.trim() || chosen.length === 0}
        onClick={create}
      >
        {m.create}
      </button>
    </Dialog>
  );
}
