import { useCallback, useEffect, useState } from "react";
import type { ApiClient } from "../../api/client";
import { type ApiError, toApiError } from "../../api/errors";
import type { Scenario, ScenarioContent, ScenarioView, ValidationReport } from "../../api/types";
import type { Guard } from "../../state/useGuard";
import { useHistory } from "../../state/useHistory";
import { useVisibleInterval } from "../../state/useVisibleInterval";

const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

/** Time without typing before the content is validated again. */
const settle = 250;

interface Options {
  client: ApiClient;
  projectId: string;
  /** The file as it was opened; a new scenario has an empty hash. */
  initial: ScenarioView;
  guard: Guard;
  onSaved: (view: ScenarioView) => void;
}

/**
 * The unsaved state of one scenario: form with undo, or file text; validation
 * while typing; and what happens when the file changes outside (SC-11).
 */
export function useScenarioEditor({ client, projectId, initial, guard, onSaved }: Options) {
  const [base, setBase] = useState(initial);
  const form = useHistory<Scenario>(initial.scenario);
  const [text, setText] = useState<string>();
  const [report, setReport] = useState<ValidationReport>(initial.report);
  const [error, setError] = useState<ApiError>();
  /** The file as it is now on disk, when it differs from the opened one. */
  const [theirs, setTheirs] = useState<ScenarioView>();
  const [comparing, setComparing] = useState(false);
  const [allowLoss, setAllowLoss] = useState(false);
  const isNew = base.hash === "";

  const formDirty = !same(form.value, base.scenario);
  const textDirty = text !== undefined && text !== base.yaml;
  const dirty = isNew || formDirty || textDirty;

  useEffect(() => {
    guard.setDirty(dirty);
  }, [dirty, guard.setDirty]);
  useEffect(() => () => guard.setDirty(false), [guard.setDirty]);

  const adopt = useCallback(
    (view: ScenarioView) => {
      setBase(view);
      form.reset(view.scenario);
      setText(undefined);
      setReport(view.report);
      setTheirs(undefined);
      setComparing(false);
      setError(undefined);
      setAllowLoss(false);
    },
    [form.reset],
  );

  const content = (): ScenarioContent => (textDirty ? { yaml: text } : { scenario: form.value });

  useEffect(() => {
    if (!formDirty && !textDirty) {
      setReport(base.report);
      return;
    }
    let current = true;
    const timer = setTimeout(() => {
      client
        .validateScenario(projectId, textDirty ? { yaml: text } : { scenario: form.value })
        .then(
          (next) => current && setReport(next),
          (failure) => current && setError(toApiError(failure)),
        );
    }, settle);
    return () => {
      current = false;
      clearTimeout(timer);
    };
  }, [client, projectId, form.value, text, formDirty, textDirty, base.report]);

  // Files edited by another program, or saved by the CLI, are picked up.
  useVisibleInterval(async () => {
    if (isNew) return;
    const latest = await client.getScenario(projectId, base.id, base.draft);
    if (latest.hash !== base.hash) {
      if (dirty) setTheirs(latest);
      else adopt(latest);
    } else if (!dirty && !same(latest, base)) adopt(latest);
  }, 2000);

  const save = async (overwrite?: ScenarioView) => {
    setError(undefined);
    const expected = overwrite?.hash ?? base.hash;
    try {
      const saved = await client.saveScenario(projectId, content(), expected, allowLoss);
      adopt(saved);
      guard.setDirty(false);
      onSaved(saved);
    } catch (failure) {
      const problem = toApiError(failure);
      if (problem.code === "conflict" && !isNew) {
        const latest = await client.getScenario(projectId, base.id, base.draft);
        if (latest.hash !== expected) {
          setTheirs(latest);
          setComparing(true);
          return;
        }
      }
      setError(problem);
    }
  };

  return {
    base,
    form,
    text,
    setText,
    report,
    error,
    theirs,
    comparing,
    setComparing,
    allowLoss,
    setAllowLoss,
    isNew,
    dirty,
    formDirty,
    textDirty,
    adopt,
    save,
    discard: () => adopt(base),
  };
}

export type ScenarioEditor = ReturnType<typeof useScenarioEditor>;
