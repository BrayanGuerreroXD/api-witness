import { Plus } from "lucide-react";
import { useState } from "react";
import type { ApiClient } from "../../api/client";
import type { AuthView, EnvironmentView } from "../../api/types";
import { Check, Field, Select, TextArea, TextInput } from "../../components/Field";
import { messages } from "../../messages";

const m = messages.settings;

const authFields: Record<AuthView["type"], (keyof AuthView)[]> = {
  none: [],
  bearer: ["token"],
  basic: ["username", "password"],
  api_key: ["header", "query", "value"],
};

const toLines = (vars: EnvironmentView["vars"]) =>
  Object.entries(vars ?? {})
    .map(([k, v]) => `${k}=${v}`)
    .join("\n");

function fromLines(text: string): Record<string, string> {
  return Object.fromEntries(
    text
      .split("\n")
      .filter((line) => line.includes("="))
      .map((line) => {
        const at = line.indexOf("=");
        return [line.slice(0, at).trim(), line.slice(at + 1)];
      }),
  );
}

interface FormProps {
  initial?: EnvironmentView;
  onSave: (environment: EnvironmentView) => void;
  onCancel: () => void;
}

function EnvironmentForm({ initial, onSave, onCancel }: FormProps) {
  const [env, setEnv] = useState<EnvironmentView>(
    initial ?? { name: "", base_url: "http://localhost:8080", auth: { type: "none" } },
  );
  const [vars, setVars] = useState(toLines(initial?.vars));
  const flag = (key: "allow_non_loopback" | "allow_unattended" | "follow_redirects") => ({
    checked: env[key] ?? false,
    onChange: (e: { target: { checked: boolean } }) => setEnv({ ...env, [key]: e.target.checked }),
  });
  return (
    <form
      className="flex flex-col gap-2 rounded border border-line p-2"
      onSubmit={(e) => {
        e.preventDefault();
        onSave({ ...env, vars: fromLines(vars) });
      }}
    >
      <Field label={m.name}>
        <TextInput
          value={env.name}
          readOnly={Boolean(initial)}
          onChange={(e) => setEnv({ ...env, name: e.target.value })}
        />
      </Field>
      <Field label={m.baseUrl}>
        <TextInput
          value={env.base_url}
          onChange={(e) => setEnv({ ...env, base_url: e.target.value })}
        />
      </Field>
      <Field label={m.authType}>
        <Select
          value={env.auth.type}
          onChange={(e) => setEnv({ ...env, auth: { type: e.target.value } })}
        >
          {Object.keys(authFields).map((type) => (
            <option key={type} value={type}>
              {type}
            </option>
          ))}
        </Select>
      </Field>
      {(authFields[env.auth.type] ?? []).map((key) => (
        <Field
          key={key}
          label={m[key as "token" | "username" | "password" | "header" | "query" | "value"]}
        >
          <TextInput
            value={env.auth[key] ?? ""}
            onChange={(e) => setEnv({ ...env, auth: { ...env.auth, [key]: e.target.value } })}
          />
        </Field>
      ))}
      {env.auth.type !== "none" && <p className="text-muted text-sm">{m.referenceHint}</p>}
      <Check label={m.nonLoopback} {...flag("allow_non_loopback")} />
      <Check label={m.unattended} {...flag("allow_unattended")} />
      <Check label={m.redirects} {...flag("follow_redirects")} />
      <Field label={m.vars}>
        <TextArea rows={3} value={vars} onChange={(e) => setVars(e.target.value)} />
      </Field>
      <div className="flex gap-2">
        <button type="submit" className="btn btn-primary">
          {m.saveEnvironment}
        </button>
        <button type="button" className="btn" onClick={onCancel}>
          {messages.common.cancel}
        </button>
      </div>
    </form>
  );
}

function SecretForm({ client, run }: Pick<Props, "client" | "run">) {
  const [name, setName] = useState("");
  const [value, setValue] = useState("");
  const [stored, setStored] = useState("");
  return (
    <form
      aria-label={m.secrets}
      className="flex flex-col items-start gap-2"
      onSubmit={(e) => {
        e.preventDefault();
        setStored("");
        run(
          client.setSecret(name, value).then(() => {
            setStored(name);
            setName("");
          }),
        );
        // The value leaves the window at once and is not kept.
        setValue("");
      }}
    >
      <h3 className="heading">{m.secrets}</h3>
      <p className="text-muted text-sm">{m.secretHint}</p>
      <Field label={m.secretName}>
        <TextInput value={name} onChange={(e) => setName(e.target.value)} />
      </Field>
      <Field label={m.secretValue}>
        <TextInput type="password" value={value} onChange={(e) => setValue(e.target.value)} />
      </Field>
      <button type="submit" className="btn" disabled={!name || !value}>
        {m.storeSecret}
      </button>
      {stored && <p role="status">{m.stored(stored)}</p>}
    </form>
  );
}

interface Props {
  client: ApiClient;
  projectId: string;
  environments: EnvironmentView[];
  run: (work: Promise<unknown>) => void;
}

/** Targets of runs; secrets are only ever references. */
export function EnvironmentsSection({ client, projectId, environments, run }: Props) {
  const [editing, setEditing] = useState<string>();
  return (
    <section aria-label={m.environments} className="flex flex-col gap-2">
      <h2 className="heading">{m.environments}</h2>
      {environments.length === 0 && <p className="text-muted">{m.noEnvironments}</p>}
      <ul className="flex flex-col gap-1">
        {environments.map((e) => (
          <li key={e.name} className="flex flex-wrap items-center gap-2">
            <span className="font-semibold">{e.name}</span>
            <span className="break-all font-mono text-muted text-sm">{e.base_url}</span>
            <button type="button" className="btn ml-auto" onClick={() => setEditing(e.name)}>
              {m.editEnvironment(e.name)}
            </button>
            <button
              type="button"
              className="btn"
              onClick={() => run(client.removeEnvironment(projectId, e.name))}
            >
              {m.removeEnvironment(e.name)}
            </button>
          </li>
        ))}
      </ul>
      {editing === undefined ? (
        <button type="button" className="btn self-start" onClick={() => setEditing("")}>
          <Plus aria-hidden="true" size={13} />
          {m.newEnvironment}
        </button>
      ) : (
        <EnvironmentForm
          key={editing}
          initial={environments.find((e) => e.name === editing)}
          onCancel={() => setEditing(undefined)}
          onSave={(environment) =>
            run(client.saveEnvironment(projectId, environment).then(() => setEditing(undefined)))
          }
        />
      )}
      <SecretForm client={client} run={run} />
    </section>
  );
}
