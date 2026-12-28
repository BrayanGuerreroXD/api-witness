import { Check, Download, Play, Redo2, Save, Undo2, X } from "lucide-react";
import { type KeyboardEvent, useState } from "react";
import type { ApiClient } from "../../api/client";
import { type ApiError, toApiError } from "../../api/errors";
import type { ScenarioView } from "../../api/types";
import { Breakable } from "../../components/Breakable";
import { Dialog } from "../../components/Dialog";
import { TextArea, Check as Tick } from "../../components/Field";
import { CodeView } from "../../components/LazyCodeView";
import { ErrorState } from "../../components/States";
import { StatusBadge } from "../../components/StatusBadge";
import { StepCard } from "../../components/StepCard";
import { messages } from "../../messages";
import type { Guard } from "../../state/useGuard";
import { useResource } from "../../state/useResource";
import { Columns } from "../Columns";
import { variableLinks } from "../links";
import { ConflictDialog } from "./ConflictDialog";
import { ExportDialog } from "./ExportDialog";
import { FormEditor } from "./FormEditor";
import { useScenarioEditor } from "./useScenarioEditor";
import { type Selection, useSelectedEvidence } from "./useSelectedEvidence";

const m = messages.scenarios;
const e = messages.editor;

export interface PaneProps {
  client: ApiClient;
  projectId: string;
  revision: number;
  initial: ScenarioView;
  guard: Guard;
  list: React.ReactNode;
  onOpenSource: (path: string, line: number) => void;
  onRun: (scenarioId: string) => void;
  /** The file was saved, approved or rejected. */
  onChanged: (view?: ScenarioView) => void;
}

type Mode = "steps" | "edit" | "yaml";

/** One scenario: read it, change it, approve it, run it. */
export function ScenarioPane(props: PaneProps) {
  const { client, projectId, revision, guard, onChanged } = props;
  const editor = useScenarioEditor({
    client,
    projectId,
    initial: props.initial,
    guard,
    onSaved: onChanged,
  });
  const { base, form, report } = editor;
  const broken = base.hash !== "" && !base.scenario.schema;
  const [mode, setMode] = useState<Mode>(broken ? "yaml" : editor.isNew ? "edit" : "steps");
  const [selected, setSelected] = useState<Selection>();
  const [exporting, setExporting] = useState(false);
  const [rejecting, setRejecting] = useState(false);
  const [failed, setFailed] = useState<ApiError>();
  const scenario = form.value;
  const steps = scenario.steps ?? [];
  const links = variableLinks(steps);
  const evidence = useSelectedEvidence({ client, projectId, revision, steps, report, selected });
  const operations = useResource(
    projectId,
    async () => (await client.listOperations(projectId)).map((o) => o.id),
    revision,
  );
  const problems = report.issues?.filter((i) => i.severity === "error").length ?? 0;

  const act = (work: Promise<ScenarioView | undefined>) => {
    setFailed(undefined);
    work.then(
      (view) => {
        if (view) editor.adopt(view);
        onChanged(view);
      },
      (failure) => setFailed(toApiError(failure)),
    );
  };
  const approve = () => act(client.approveDraft(projectId, base.id, base.hash));
  const reject = () => {
    setRejecting(false);
    act(client.rejectDraft(projectId, base.id).then(() => undefined));
  };

  const keys = (event: KeyboardEvent) => {
    if (mode !== "edit" || !(event.ctrlKey || event.metaKey)) return;
    const key = event.key.toLowerCase();
    if (key === "s") {
      event.preventDefault();
      if (editor.dirty) editor.save();
      return;
    }
    // Inside a text field the field's own undo applies.
    if ((event.target as HTMLElement).matches("input:not([type=checkbox]), textarea")) return;
    if (key === "z" && !event.shiftKey) form.undo();
    else if (key === "y" || (key === "z" && event.shiftKey)) form.redo();
    else return;
    event.preventDefault();
  };

  const tab = (value: Mode, label: string, blocked: boolean) => (
    <button
      type="button"
      aria-pressed={mode === value}
      disabled={blocked}
      onClick={() => setMode(value)}
      className="btn aria-pressed:bg-selected aria-pressed:font-semibold"
    >
      {label}
    </button>
  );
  const status = base.draft ? "draft" : base.approved ? "approved" : "needs_approval";

  return (
    <Columns
      source={evidence.source}
      onOpen={(ref) => props.onOpenSource(ref.path ?? "", ref.start_line ?? 1)}
      listTitle={m.list}
      detailTitle={scenario.name || base.name}
      subject={evidence.subject}
      list={props.list}
    >
      {/* biome-ignore lint/a11y/noStaticElementInteractions: shortcuts for the controls inside. */}
      <div className="flex min-h-0 flex-1 flex-col" onKeyDown={keys}>
        <header className="flex flex-col gap-1 border-line border-b bg-raised px-3 py-2">
          <div className="flex flex-wrap items-center gap-2">
            <h1 className="font-semibold text-lg">{scenario.name || base.name}</h1>
            {!editor.isNew && <StatusBadge status={status} />}
            {editor.dirty && <span className="text-sm text-warning">{e.unsaved}</span>}
            {problems > 0 && <span className="text-sm text-warning">{e.problems(problems)}</span>}
          </div>
          {scenario.purpose && <p>{scenario.purpose}</p>}
          <p className="wrap-anywhere text-muted text-sm">
            <span className="font-mono">
              <Breakable text={base.file} />
            </span>
            {scenario.created_by && ` · ${m.createdBy(scenario.created_by)}`}
          </p>
          <div className="flex flex-wrap items-center gap-2 pt-1">
            <fieldset aria-label={m.view} className="flex gap-1">
              {tab("steps", m.steps, broken || editor.textDirty)}
              {!base.draft && tab("edit", e.edit, broken || editor.textDirty)}
              {tab("yaml", m.yaml, editor.formDirty || editor.isNew)}
            </fieldset>
            {mode === "edit" && (
              <>
                <button type="button" className="btn" disabled={!form.canUndo} onClick={form.undo}>
                  <Undo2 aria-hidden="true" size={13} />
                  {e.undo}
                </button>
                <button type="button" className="btn" disabled={!form.canRedo} onClick={form.redo}>
                  <Redo2 aria-hidden="true" size={13} />
                  {e.redo}
                </button>
              </>
            )}
            <span className="ml-auto flex flex-wrap gap-2">
              {editor.dirty && (
                <>
                  <button
                    type="button"
                    className="btn btn-primary"
                    disabled={report.comments_lost && editor.formDirty && !editor.allowLoss}
                    onClick={() => editor.save()}
                  >
                    <Save aria-hidden="true" size={13} />
                    {messages.common.save}
                  </button>
                  {!editor.isNew && (
                    <button type="button" className="btn" onClick={editor.discard}>
                      {e.discard}
                    </button>
                  )}
                </>
              )}
              {base.draft && (
                <>
                  <button type="button" className="btn btn-primary" onClick={approve}>
                    <Check aria-hidden="true" size={13} />
                    {m.approve}
                  </button>
                  <button type="button" className="btn" onClick={() => setRejecting(true)}>
                    <X aria-hidden="true" size={13} />
                    {m.reject}
                  </button>
                </>
              )}
              {!base.draft && !editor.dirty && (
                <>
                  {!base.approved && !broken && (
                    <button type="button" className="btn" onClick={approve}>
                      {e.approveAgain}
                    </button>
                  )}
                  <button type="button" className="btn" onClick={() => setExporting(true)}>
                    <Download aria-hidden="true" size={13} />
                    {messages.run.export}
                  </button>
                  <button
                    type="button"
                    className="btn btn-primary"
                    disabled={!report.valid}
                    onClick={() => props.onRun(base.id)}
                  >
                    <Play aria-hidden="true" size={13} />
                    {m.run}
                  </button>
                </>
              )}
            </span>
          </div>
        </header>
        {editor.theirs && (
          <div role="alert" className="flex items-center gap-2 border-line border-b bg-raised p-2">
            <span className="text-warning">{e.changedOutside}</span>
            <button type="button" className="btn" onClick={() => editor.setComparing(true)}>
              {e.compare}
            </button>
          </div>
        )}
        {report.comments_lost && editor.formDirty && (
          <div className="flex flex-col gap-1 border-line border-b bg-raised p-2 text-warning">
            <p>{e.commentsLost}</p>
            <Tick
              label={e.allowLoss}
              checked={editor.allowLoss}
              onChange={(event) => editor.setAllowLoss(event.target.checked)}
            />
          </div>
        )}
        {(editor.error ?? failed) && (
          <ErrorState error={(editor.error ?? failed) as ApiError} inline />
        )}
        {broken && <p className="p-2 text-warning">{e.broken}</p>}
        {mode === "yaml" ? (
          base.draft ? (
            <div className="grid min-h-0 flex-1 overflow-auto p-3">
              <CodeView text={base.yaml} label={messages.code.yaml} language="yaml" />
            </div>
          ) : (
            <div className="flex min-h-0 flex-1 flex-col gap-1 p-3">
              <TextArea
                aria-label={messages.code.yaml}
                value={editor.text ?? base.yaml}
                onChange={(event) => editor.setText(event.target.value)}
                className="min-h-64 flex-1 resize-none"
              />
              {report.issues?.map((issue) => (
                <p key={`${issue.line}-${issue.message}`} className="text-sm text-warning">
                  {issue.line ? `${issue.line}: ` : ""}
                  {issue.message}
                </p>
              ))}
            </div>
          )
        ) : (
          <div
            // biome-ignore lint/a11y/noNoninteractiveTabindex: the scrolling area must take the keyboard.
            tabIndex={0}
            className="relative flex min-h-0 flex-col gap-3 overflow-auto p-3"
          >
            {mode === "edit" ? (
              <FormEditor editor={editor} operations={operations.data ?? []} />
            ) : (
              steps.map((step, i) => (
                <StepCard
                  key={step.id}
                  index={i + 1}
                  step={step}
                  labels={(step.assert ?? []).map(
                    (_, index) =>
                      report.labels?.find((l) => l.step_id === step.id && l.index === index)?.label,
                  )}
                  issues={report.issues?.filter((issue) => issue.step_id === step.id) ?? []}
                  uses={links[i]?.uses ?? []}
                  usedBy={links[i]?.usedBy ?? []}
                  selected={selected?.step === step.id ? selected.assertion : undefined}
                  onSelect={(assertion) => setSelected({ step: step.id, assertion })}
                />
              ))
            )}
          </div>
        )}
      </div>
      {editor.comparing && <ConflictDialog editor={editor} />}
      {exporting && (
        <ExportDialog
          client={client}
          projectId={projectId}
          scenarioId={base.id}
          onClose={() => setExporting(false)}
        />
      )}
      {rejecting && (
        <Dialog title={m.reject} onClose={() => setRejecting(false)}>
          <p>{e.rejectConfirm}</p>
          <button type="button" className="btn self-start" onClick={reject}>
            {m.reject}
          </button>
        </Dialog>
      )}
    </Columns>
  );
}
