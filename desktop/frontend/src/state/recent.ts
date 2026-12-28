/* The core lists projects by id, so the window remembers what was opened last. */
const key = "apiwitness.recent";

export function recentIds(): string[] {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(key) ?? "[]");
    return Array.isArray(stored) ? stored.filter((id) => typeof id === "string") : [];
  } catch {
    return [];
  }
}

export function remember(id: string): void {
  const next = [id, ...recentIds().filter((other) => other !== id)].slice(0, 10);
  try {
    localStorage.setItem(key, JSON.stringify(next));
  } catch {
    // Without storage the order is simply not kept.
  }
}

/** Projects with the most recently opened first. */
export function byRecency<T extends { id: string }>(projects: T[]): T[] {
  const order = recentIds();
  const rank = (p: T) => {
    const i = order.indexOf(p.id);
    return i < 0 ? order.length : i;
  };
  return [...projects].sort((a, b) => rank(a) - rank(b));
}

/** Forgets the projects that were deleted, so that no trace of them stays. */
export function keepOnly(projects: { id: string }[]): void {
  const ids = new Set(projects.map((p) => p.id));
  try {
    localStorage.setItem(key, JSON.stringify(recentIds().filter((id) => ids.has(id))));
  } catch {
    // Without storage there is nothing to forget.
  }
}
