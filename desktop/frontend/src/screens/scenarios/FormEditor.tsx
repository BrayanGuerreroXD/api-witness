import { Plus } from "lucide-react";
import { Field, TextInput } from "../../components/Field";
import { messages } from "../../messages";
import { addStep, moveStep, withStep } from "./model";
import { StepEditor } from "./StepEditor";
import type { ScenarioEditor } from "./useScenarioEditor";

const m = messages.editor;

/** The form of a whole scenario. */
export function FormEditor({
  editor,
  operations,
}: {
  editor: ScenarioEditor;
  operations: string[];
}) {
  const { form, report, isNew } = editor;
  const scenario = form.value;
  const steps = scenario.steps ?? [];
  return (
    <>
      <div className="flex flex-wrap gap-2">
        <Field label={m.name}>
          <TextInput
            value={scenario.name}
            onChange={(e) => form.set({ ...scenario, name: e.target.value })}
          />
        </Field>
        <Field label={m.id}>
          <TextInput
            value={scenario.id}
            // The id names the file, so it is fixed once saved.
            readOnly={!isNew}
            onChange={(e) => form.set({ ...scenario, id: e.target.value })}
          />
        </Field>
        <Field label={m.purpose}>
          <TextInput
            value={scenario.purpose ?? ""}
            onChange={(e) => form.set({ ...scenario, purpose: e.target.value || undefined })}
            className="w-80"
          />
        </Field>
      </div>
      {report.issues
        ?.filter((issue) => !issue.step_id)
        .map((issue) => (
          <p key={`${issue.path}-${issue.message}`} className="text-sm text-warning">
            {issue.message}
          </p>
        ))}
      {steps.map((step, i) => (
        <StepEditor
          // biome-ignore lint/suspicious/noArrayIndexKey: the id is one of the edited fields.
          key={i}
          index={i}
          total={steps.length}
          step={step}
          operations={operations}
          issues={report.issues?.filter((issue) => issue.path?.startsWith(`steps[${i}]`)) ?? []}
          onChange={(next) => form.set(withStep(scenario, i, next))}
          onMove={(by) => form.set(moveStep(scenario, i, by))}
          onRemove={() => form.set({ ...scenario, steps: steps.filter((_, j) => j !== i) })}
        />
      ))}
      <button
        type="button"
        className="btn self-start"
        disabled={operations.length === 0}
        onClick={() => form.set(addStep(scenario, operations[0] ?? ""))}
      >
        <Plus aria-hidden="true" size={13} />
        {m.addStep}
      </button>
    </>
  );
}
