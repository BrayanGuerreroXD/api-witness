import { useState } from "react";
import type { ApiClient } from "../../api/client";
import type { SettingsView } from "../../api/types";
import { Dialog } from "../../components/Dialog";
import { Field, Select, TextArea, TextInput } from "../../components/Field";
import { ErrorState, Loading } from "../../components/States";
import { messages } from "../../messages";
import { useResource } from "../../state/useResource";
import { AgentBilling, agentNote } from "../InvestigateDialog";

const m = messages.settings;

interface Props {
  client: ApiClient;
  projectId: string;
  settings: SettingsView;
  run: (work: Promise<unknown>) => void;
}

/** Exclusions, export folder, editor and theme. */
export function GeneralSection({ client, projectId, settings, run }: Props) {
  const [exclude, setExclude] = useState((settings.exclude ?? []).join("\n"));
  const [editor, setEditor] = useState(settings.editor ?? "");
  const [theme, setTheme] = useState(settings.theme);
  const [exportsDir, setExportsDir] = useState(settings.exports_dir);
  const save = () =>
    run(
      client.updateSettings(projectId, {
        exclude: exclude
          .split("\n")
          .map((line) => line.trim())
          .filter(Boolean),
        editor,
        theme,
        ...(exportsDir === settings.exports_dir ? {} : { exports_dir: exportsDir }),
      }),
    );
  return (
    <form
      aria-label={m.save}
      className="flex flex-col items-start gap-2"
      onSubmit={(e) => {
        e.preventDefault();
        save();
      }}
    >
      <Field label={m.exclude}>
        <TextArea rows={3} value={exclude} onChange={(e) => setExclude(e.target.value)} />
      </Field>
      <Field label={m.exportsDir}>
        <TextInput
          value={exportsDir}
          onChange={(e) => setExportsDir(e.target.value)}
          className="w-96"
        />
      </Field>
      <Field label={m.editor}>
        <TextInput value={editor} onChange={(e) => setEditor(e.target.value)} className="w-96" />
      </Field>
      <p className="text-muted text-sm">{m.editorHint}</p>
      <Field label={m.theme}>
        <Select value={theme} onChange={(e) => setTheme(e.target.value)}>
          {(["system", "light", "dark"] as const).map((value) => (
            <option key={value} value={value}>
              {m.themes[value]}
            </option>
          ))}
        </Select>
      </Field>
      <button type="submit" className="btn btn-primary">
        {m.save}
      </button>
    </form>
  );
}

/** How much history is kept, and deleting it. */
export function HistorySection({ client, projectId, settings, run }: Props) {
  const [runs, setRuns] = useState(String(settings.history_max_runs));
  const [days, setDays] = useState(String(settings.history_max_days));
  const [deleting, setDeleting] = useState(false);
  return (
    <section aria-label={m.history} className="flex flex-col items-start gap-2">
      <h2 className="heading">{m.history}</h2>
      <Field label={m.maxRuns}>
        <TextInput type="number" min={1} value={runs} onChange={(e) => setRuns(e.target.value)} />
      </Field>
      <Field label={m.maxDays}>
        <TextInput type="number" min={1} value={days} onChange={(e) => setDays(e.target.value)} />
      </Field>
      <div className="flex gap-2">
        <button
          type="button"
          className="btn"
          onClick={() =>
            run(
              client.updateSettings(projectId, {
                history_max_runs: Number(runs),
                history_max_days: Number(days),
              }),
            )
          }
        >
          {messages.common.save}
        </button>
        <button type="button" className="btn" onClick={() => setDeleting(true)}>
          {m.deleteHistory}
        </button>
      </div>
      {deleting && (
        <Dialog title={m.deleteHistory} onClose={() => setDeleting(false)}>
          <p>{m.deleteHistoryConfirm}</p>
          <button
            type="button"
            className="btn self-start"
            onClick={() => {
              setDeleting(false);
              run(client.deleteHistory(projectId));
            }}
          >
            {messages.common.confirm}
          </button>
        </Dialog>
      )}
    </section>
  );
}

/** What each agent can do, who pays, and which billing may be used. */
export function AgentsSection({ client, projectId, settings, run }: Props) {
  // The billing setting changes what may be launched, so the list is read again.
  const agents = useResource(`agents ${settings.agent_billing}`, () => client.listAgents());
  return (
    <section aria-label={m.agents} className="flex flex-col gap-1">
      <h2 className="heading">{m.agents}</h2>
      <Field label={m.billing}>
        <Select
          value={settings.agent_billing}
          onChange={(e) => run(client.updateSettings(projectId, { agent_billing: e.target.value }))}
        >
          {(["subscription", "any"] as const).map((value) => (
            <option key={value} value={value}>
              {m.billingChoices[value]}
            </option>
          ))}
        </Select>
      </Field>
      <p className="text-muted text-sm">{m.billingHint}</p>
      {agents.loading && <Loading />}
      {agents.error && <ErrorState error={agents.error} retry={agents.reload} inline />}
      <ul>
        {agents.data?.map((a) => (
          <li key={a.name}>
            <span className="font-semibold">{a.name}</span>{" "}
            <span className="text-muted text-sm">{agentNote(a)}</span> <AgentBilling agent={a} />
          </li>
        ))}
      </ul>
    </section>
  );
}
