/** "2026-12-27T14:03:11Z" as "27 Dec 14:03", in UTC so that it never shifts. */
export function formatTime(iso: string): string {
  const date = new Date(iso);
  const day = date.toLocaleDateString("en-GB", { day: "numeric", month: "short", timeZone: "UTC" });
  return `${day} ${date.toISOString().slice(11, 16)}`;
}
