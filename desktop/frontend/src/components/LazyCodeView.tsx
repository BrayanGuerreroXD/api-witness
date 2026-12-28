import { type ComponentProps, lazy, Suspense } from "react";
import { messages } from "../messages";

// CodeMirror and its languages load with the first excerpt that is shown.
const Viewer = lazy(() => import("./CodeView").then((m) => ({ default: m.CodeView })));

export function CodeView(props: ComponentProps<typeof Viewer>) {
  return (
    <Suspense fallback={<p className="text-muted text-sm">{messages.states.loading}</p>}>
      <Viewer {...props} />
    </Suspense>
  );
}
