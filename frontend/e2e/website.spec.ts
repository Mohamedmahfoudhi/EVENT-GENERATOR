import { expect, test } from "@playwright/test";
import { createDraft, createOrganization, newEmail, png, register, signIn, visitor } from "./helpers";

test("the design of a page is chosen, customized and published", async ({ request, browser }) => {
  const page = await visitor(browser);
  const email = newEmail("design");
  await register(page, request, "Nour", email);
  await signIn(page, email);
  await createOrganization(page, "Design Org");
  const title = `Atelier ${Date.now()}`;
  await createDraft(page, title, "Workshop");
  await page.getByRole("navigation", { name: "Event sections" }).getByRole("link", { name: "Website" }).click();
  const preview = page.getByRole("region", { name: "Preview of the page" });
  await expect(preview.getByText(title)).toBeVisible();

  // The preview follows the settings before they are saved.
  await page.getByText("Customize Opening").click();
  await page.getByLabel("Style").nth(1).selectOption("poster");
  await page.getByLabel("Title", { exact: true }).nth(1).fill("Un autre titre");
  await expect(preview.getByText("Un autre titre")).toBeVisible();
  await page.getByLabel("Image", { exact: true }).last().setInputFiles({ name: "c.png", mimeType: "image/png", buffer: png() });
  await expect(preview.locator("img")).toHaveCount(1);
  await page.getByRole("checkbox", { name: "Venue" }).uncheck();

  await page.getByRole("tab", { name: "Colors and type" }).click();
  await page.getByLabel("Text", { exact: true }).fill("#dddddd");
  await expect(page.getByText(/too close to the background/).first()).toBeVisible();
  await expect(page.getByRole("button", { name: "Save changes" })).toBeDisabled();
  await page.getByLabel("Text", { exact: true }).fill("#112233");
  await page.getByRole("button", { name: "Save changes" }).click();
  await expect(page.getByText("Changes saved")).toBeVisible();

  // Another template keeps the texts.
  await page.getByRole("button", { name: "Change the template" }).click();
  await page.getByRole("button", { name: /Seminar/ }).click();
  await expect(preview.getByText("Un autre titre")).toBeVisible();
  await page.getByRole("button", { name: "Save changes" }).click();
  await expect(page.getByRole("button", { name: "Undo my changes" })).toHaveCount(0);

  const [tab] = await Promise.all([page.waitForEvent("popup"), page.getByRole("link", { name: "Preview" }).click()]);
  await expect(tab.getByRole("heading", { level: 1, name: "Un autre titre" })).toBeVisible();
  await expect(tab.getByText("Aperçu. Seule votre équipe voit cette page.").or(tab.getByText("Preview. Only your team"))).toBeVisible();
});
