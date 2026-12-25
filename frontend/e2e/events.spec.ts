import { expect, test, type Page } from "@playwright/test";
import { createOrganization, newEmail, png, register, signIn, visitor } from "./helpers";

async function createDraft(page: Page, title: string) {
  await page.getByRole("link", { name: "Events", exact: true }).click();
  await page.getByRole("link", { name: "Create an event" }).click();
  await page.getByLabel("Title").fill(title);
  await page.getByLabel("Main language").selectOption("fr");
  await page.getByRole("button", { name: "Continue" }).click();
  await page.getByLabel("Starts").fill("2030-03-10T09:00");
  await page.getByLabel("Ends").fill("2030-03-10T17:00");
  await page.getByRole("button", { name: "Create the draft" }).click();
  await expect(page.getByRole("heading", { level: 1, name: title })).toBeVisible();
}

test("an event is prepared, published, shared and cancelled", async ({ request, browser }) => {
  const page = await visitor(browser);
  const email = newEmail("events");
  await register(page, request, "Amira", email);
  await signIn(page, email);
  await createOrganization(page, "ATIC Tunis");
  const title = `Conférence IA ${Date.now()}`;
  await createDraft(page, title);
  const slug = title.toLowerCase().replace("é", "e").replaceAll(" ", "-");
  await expect(page.getByLabel("Public address of the event")).toContainText(slug);
  await expect(page.getByRole("button", { name: "Publish" })).toBeDisabled();
  const guest = await visitor(browser);
  await guest.goto(`/e/${slug}`);
  await expect(guest.getByRole("heading", { name: "There is no door here" })).toBeVisible();

  // Details, in two languages
  await page.getByRole("link", { name: "Name the venue" }).click();
  await page.getByLabel("Venue").fill("Cité de la culture");
  await page.getByLabel("City").fill("Tunis");
  await page.getByLabel("Description", { exact: true }).fill("Une journée pour comprendre.");
  await page.getByRole("button", { name: "Add العربية" }).click();
  await page.getByLabel("Title", { exact: true }).fill("مؤتمر الذكاء الاصطناعي");
  await page.getByLabel("Cover image", { exact: true }).last().setInputFiles({ name: "c.png", mimeType: "image/png", buffer: png() });
  await expect(page.getByRole("button", { name: "Remove the image" })).toBeVisible();
  await page.getByRole("button", { name: "Save changes" }).click();
  await expect(page.getByText("Changes saved")).toBeVisible();

  // Programme
  await page.getByRole("link", { name: "Programme" }).click();
  await page.getByRole("button", { name: "Add a speaker" }).click();
  await page.getByRole("dialog").getByLabel("Name").fill("Leila Haddad");
  await page.getByRole("dialog").getByRole("button", { name: "Save changes" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await page.getByRole("button", { name: "Add a session" }).click();
  await page.getByRole("dialog").getByLabel("Title (Français)").fill("Ouverture");
  await page.getByRole("dialog").getByLabel("Ends").fill("2030-03-10T10:00");
  await page.getByRole("dialog").getByLabel("Leila Haddad").check();
  await page.getByRole("dialog").getByRole("button", { name: "Save changes" }).click();
  await expect(page.getByText("Ouverture")).toBeVisible();

  // Publication
  await page.getByRole("button", { name: "Publish" }).click();
  await expect(page.getByText("The event is now: Published")).toBeVisible();
  await guest.goto(`/e/${slug}`);
  await expect(guest).toHaveTitle(`${title} | ATIC Tunis`);
  await expect(guest.getByRole("heading", { level: 1, name: title })).toBeVisible();
  await expect(guest.getByRole("region", { name: "Programme" })).toContainText("09:00 – 10:00");
  await expect(guest.locator('meta[property="og:image"]')).toHaveAttribute("content", /^http.*\/api\/v1\/files\/events\//);
  await guest.getByRole("link", { name: "العربية" }).first().click();
  await expect(guest.getByRole("heading", { level: 1, name: "مؤتمر الذكاء الاصطناعي" })).toBeVisible();
  await expect(guest.locator("html")).toHaveAttribute("dir", "rtl");
  await guest.goto(`/events?q=${encodeURIComponent(title)}`);
  await expect(guest.getByRole("link", { name: title })).toBeVisible();

  // The old address redirects to the new one.
  await page.getByRole("link", { name: "Overview" }).last().click();
  await page.getByRole("button", { name: "Change the address" }).click();
  await page.getByLabel("End of the address").fill(`${slug}-tunis`);
  await expect(page.getByText("This address is available.")).toBeVisible();
  await page.getByRole("dialog").getByRole("button", { name: "Save changes" }).click();
  await expect(page.getByText("Address changed")).toBeVisible();
  await guest.goto(`/e/${slug}?lang=ar`);
  await expect(guest).toHaveURL(new RegExp(`/e/${slug}-tunis\\?lang=ar$`));

  // Cancellation
  await page.getByRole("button", { name: "More actions" }).click();
  await page.getByRole("menuitem", { name: "Cancel the event" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Cancel the event" }).click();
  await expect(page.getByText("The event is now: Cancelled")).toBeVisible();
  await guest.goto(`/e/${slug}-tunis?lang=en`);
  await expect(guest.getByText("Cet événement est annulé.")).toBeVisible();
});

test("a private event only opens with its secret link", async ({ request, browser }) => {
  const page = await visitor(browser);
  const email = newEmail("private");
  await register(page, request, "Sami", email);
  await signIn(page, email);
  await createOrganization(page, "Private Org");
  const title = `Board ${Date.now()}`;
  await createDraft(page, title);
  await page.getByRole("link", { name: "Details" }).click();
  await page.getByLabel("How people attend").selectOption("online");
  await page.getByLabel("Link to join online").fill("https://meet.example.tn/board");
  await page.getByLabel("Who can see the page").selectOption("private");
  await page.getByRole("button", { name: "Save changes" }).click();
  await expect(page.getByText("Changes saved")).toBeVisible();
  await page.getByRole("button", { name: "Publish" }).click();
  await expect(page.getByText("The event is now: Published")).toBeVisible();
  await page.getByRole("link", { name: "Overview" }).last().click();
  const secret = (await page.getByRole("link", { name: "Open", exact: true }).getAttribute("href"))!;
  const guest = await visitor(browser);
  await guest.goto(secret.split("?")[0]);
  await expect(guest.getByRole("heading", { name: "There is no door here" })).toBeVisible();
  await guest.goto(secret);
  await expect(guest.getByRole("heading", { level: 1, name: title })).toBeVisible();
  expect(await guest.content()).not.toContain("meet.example.tn");
});
