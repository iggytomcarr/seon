// seon/frontend/tests/app.spec.ts
// Playwright e2e tests for Seon desktop app.
// These tests validate the core UI contract using data-testid selectors.

import { test, expect } from "@playwright/test";

// Verify the app shell renders with all major layout sections.
test("app shell renders with sidebar, canvas, and details panel", async ({
  page,
}) => {
  await page.goto("/");

  await expect(page.getByTestId("app-shell")).toBeVisible();
  await expect(page.getByTestId("top-bar")).toBeVisible();
  await expect(page.getByTestId("sidebar")).toBeVisible();
  await expect(page.getByTestId("graph-canvas")).toBeVisible();
  await expect(page.getByTestId("details-panel")).toBeVisible();
});

// Verify the top bar shows the app title and reindex button.
test("top bar displays title and reindex button", async ({ page }) => {
  await page.goto("/");

  const title = page.locator(".top-bar__title");
  await expect(title).toHaveText("Seon");

  const reindexBtn = page.getByTestId("reindex-btn");
  await expect(reindexBtn).toBeVisible();
  await expect(reindexBtn).toBeDisabled(); // disabled when no project is open
});

// Verify the index status message shows default state.
test("index status shows default message when no project open", async ({
  page,
}) => {
  await page.goto("/");

  const status = page.getByTestId("index-status");
  await expect(status).toContainText("No project open");
});

// Verify the open project button is present and clickable.
test("sidebar shows open project button", async ({ page }) => {
  await page.goto("/");

  const btn = page.getByTestId("open-project-btn");
  await expect(btn).toBeVisible();
  await expect(btn).toHaveText("Open Project");
});

// Verify the search input is present and functional.
test("search input accepts text", async ({ page }) => {
  await page.goto("/");

  const searchInput = page.getByTestId("search-input");
  await expect(searchInput).toBeVisible();
  await searchInput.fill("utils");
  await expect(searchInput).toHaveValue("utils");
});

// Verify filter checkboxes are present and togglable.
test("filter checkboxes are checked by default", async ({ page }) => {
  await page.goto("/");

  const routesFilter = page.getByTestId("filter-routes");
  const filesFilter = page.getByTestId("filter-files");

  await expect(routesFilter).toBeChecked();
  await expect(filesFilter).toBeChecked();
});

// Verify the empty state is shown when no project is loaded.
test("graph canvas shows empty state when no project loaded", async ({
  page,
}) => {
  await page.goto("/");

  const emptyText = page.locator(".empty-state__text");
  await expect(emptyText).toHaveText("Open a Next.js project to begin");
});

// Verify the details panel shows the placeholder message.
test("details panel shows placeholder when no node selected", async ({
  page,
}) => {
  await page.goto("/");

  const empty = page.locator(".details-panel__empty");
  await expect(empty).toHaveText("Click a node to see details");
});

// Verify filter toggles can be unchecked.
test("filter checkboxes can be toggled off", async ({ page }) => {
  await page.goto("/");

  const routesFilter = page.getByTestId("filter-routes");
  await routesFilter.uncheck();
  await expect(routesFilter).not.toBeChecked();

  const filesFilter = page.getByTestId("filter-files");
  await filesFilter.uncheck();
  await expect(filesFilter).not.toBeChecked();
});

// Verify the progress bar is not shown in idle state.
test("progress bar is not visible when idle", async ({ page }) => {
  await page.goto("/");

  const progressBar = page.getByTestId("progress-bar");
  await expect(progressBar).not.toBeVisible();
});
