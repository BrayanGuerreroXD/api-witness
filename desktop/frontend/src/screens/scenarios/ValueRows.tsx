import { Plus, X } from "lucide-react";
import { TextInput } from "../../components/Field";
import { messages } from "../../messages";
import { parseValue, removeKey, renameKey, valueText } from "./model";

const m = messages.editor;

interface Props {
  /** Names the section, such as Path or Headers. */
  title: string;
  values: Record<string, unknown>;
  onChange: (values: Record<string, unknown>) => void;
  /** Values that are always text, such as headers and extractions. */
  textOnly?: boolean;
}

/** Name and value rows of one part of a step. */
export function ValueRows({ title, values, onChange, textOnly }: Props) {
  const add = () => {
    let name = "name";
    for (let n = 2; name in values; n++) name = `name${n}`;
    onChange({ ...values, [name]: "" });
  };
  return (
    <fieldset className="flex flex-col gap-1">
      <legend className="heading">{title}</legend>
      {Object.entries(values).map(([name, value], i) => (
        // biome-ignore lint/suspicious/noArrayIndexKey: the name is what is being edited.
        <div key={i} className="flex gap-1">
          <TextInput
            aria-label={m.key(title)}
            value={name}
            onChange={(e) =>
              e.target.value && !(e.target.value in values)
                ? onChange(renameKey(values, name, e.target.value))
                : undefined
            }
            className="w-40"
          />
          <TextInput
            aria-label={m.value(name)}
            value={valueText(value)}
            onChange={(e) =>
              onChange({
                ...values,
                [name]: textOnly ? e.target.value : parseValue(e.target.value, value),
              })
            }
            className="min-w-0 flex-1"
          />
          <button
            type="button"
            className="btn"
            aria-label={m.removeRow(name)}
            onClick={() => onChange(removeKey(values, name))}
          >
            <X aria-hidden="true" size={13} />
          </button>
        </div>
      ))}
      <button type="button" className="btn self-start" onClick={add}>
        <Plus aria-hidden="true" size={13} />
        {m.addRow(title)}
      </button>
    </fieldset>
  );
}
