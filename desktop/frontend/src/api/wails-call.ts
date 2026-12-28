/* How the bindings are loaded and called. */
import { toApiError } from "./errors";
import type { Wire } from "./types";

export const pageSize = 500;

/*
 * The bindings are loaded on demand, so that the Wails runtime never starts in
 * a plain browser.
 */
export const services = () =>
  import("../../bindings/github.com/brayanguerrero/apiwitness/desktop/services");

export async function call<T>(run: () => PromiseLike<T>): Promise<Wire<T>> {
  try {
    return (await run()) as Wire<T>;
  } catch (error) {
    throw toApiError(error);
  }
}

/** Reads every page of a list. */
export async function all<T>(
  read: (cursor: string) => PromiseLike<{ items: unknown; next_cursor?: string }>,
): Promise<T[]> {
  const items: T[] = [];
  let cursor = "";
  do {
    const page = await call(() => read(cursor));
    items.push(...((page.items as T[] | null) ?? []));
    cursor = (page.next_cursor as string | undefined) ?? "";
  } while (cursor);
  return items;
}
