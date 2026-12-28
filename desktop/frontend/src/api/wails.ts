import { type ApiClient, sourceContext } from "./client";
import { ApiError, toApiError } from "./errors";
import type { OperationSummary, ProjectSummary, Wire } from "./types";

const pageSize = 500;

/** Reads every page of a list. */
async function all<T>(
  read: (cursor: string) => PromiseLike<{ items: T[] | null; next_cursor?: string }>,
): Promise<T[]> {
  const items: T[] = [];
  let cursor = "";
  do {
    const page = await read(cursor);
    items.push(...(page.items ?? []));
    cursor = page.next_cursor ?? "";
  } while (cursor);
  return items;
}

async function call<T>(run: () => PromiseLike<T>): Promise<Wire<T>> {
  try {
    return (await run()) as Wire<T>;
  } catch (error) {
    throw toApiError(error);
  }
}

/*
 * The bindings are loaded on demand, so that the Wails runtime never starts in
 * a plain browser.
 */
const services = () =>
  import("../../bindings/github.com/brayanguerrero/apiwitness/desktop/services");

/** Client backed by the generated Wails bindings. */
export function createWailsClient(): ApiClient {
  return {
    info: async () => (await services()).System.Info(),
    chooseFolder: () => call(async () => (await services()).Projects.ChooseFolder()),
    listProjects: async () => {
      const { Projects } = await services();
      return all<ProjectSummary>((cursor) =>
        call(() => Projects.ListProjects({ cursor, limit: pageSize })),
      );
    },
    getProject: (id) =>
      call(async () => (await services()).Projects.GetProject({ project_id: id })),
    analyze: async (path, { onProgress, signal }) => {
      const [{ Projects }, { AnalyzeProgress }, { Events }] = await Promise.all([
        services(),
        import("../../bindings/events"),
        import("@wailsio/runtime"),
      ]);
      signal.throwIfAborted();
      const operation = crypto.randomUUID();
      const off = Events.On(AnalyzeProgress, ({ data }) => {
        if (data.operation_id === operation) onProgress(data.progress);
      });
      const running = Projects.Analyze(operation, { path });
      const cancel = () => void running.cancel();
      signal.addEventListener("abort", cancel);
      try {
        return await call(() => running);
      } catch (error) {
        // Wails rejects a cancelled call without the answer of the core.
        if (signal.aborted) throw new ApiError("cancelled", "the analysis was cancelled");
        throw error;
      } finally {
        signal.removeEventListener("abort", cancel);
        off();
      }
    },
    listOperations: async (id) => {
      const { Knowledge } = await services();
      return all<OperationSummary>((cursor) =>
        call(() => Knowledge.ListOperations({ project_id: id, cursor, limit: pageSize })),
      );
    },
    getOperation: (id, operation) =>
      call(async () => (await services()).Knowledge.GetOperation({ project_id: id, operation })),
    getSource: (id, ref) =>
      call(async () => {
        const start = ref.start_line ?? 1;
        return (await services()).Knowledge.GetSource({
          project_id: id,
          path: ref.path ?? "",
          start_line: Math.max(1, start - sourceContext),
          end_line: (ref.end_line ?? start) + sourceContext,
        });
      }),
    openInEditor: (id, path, line) =>
      call(async () => (await services()).Knowledge.OpenInEditor({ project_id: id, path, line })),
    changes: (id, since) =>
      call(async () => (await services()).Watcher.Changes({ project_id: id, since_id: since })),
  };
}
