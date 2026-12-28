import { expect, test } from "@playwright/test";

test("the shell works on the fake", async ({ page }) => {
  await page.goto("/");

  const nav = page.getByRole("navigation", { name: "Sections" });
  await expect(nav.getByRole("button")).toHaveText([
    "Overview",
    "API",
    "Scenarios",
    "Runs",
    "Settings",
  ]);
  const footer = page.getByRole("contentinfo");
  await expect(footer.getByRole("status")).toHaveText("Version 0.0.0-fake");

  await page.getByRole("button", { name: /^users-mvc/ }).click();
  await nav.getByRole("button", { name: "Runs" }).click();
  await expect(nav.getByRole("button", { name: "Runs" })).toHaveAttribute("aria-current", "page");
});

test("an analysis shows progress and can be cancelled", async ({ page }) => {
  await page.goto("/");

  await page.getByRole("button", { name: "Open a folder" }).click();
  await expect(page.getByRole("progressbar")).toBeVisible();
  await page.getByRole("button", { name: "Cancel analysis" }).click();
  await expect(page.getByRole("progressbar")).toBeHidden();
  await expect(page.getByRole("button", { name: "Open a folder" })).toBeEnabled();
});
