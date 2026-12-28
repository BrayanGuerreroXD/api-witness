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
  await expect(page.getByRole("status")).toHaveText("Version 0.0.0-fake");

  await nav.getByRole("button", { name: "Runs" }).click();
  await expect(nav.getByRole("button", { name: "Runs" })).toHaveAttribute("aria-current", "page");
});
