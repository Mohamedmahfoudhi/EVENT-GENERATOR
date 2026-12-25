import { readFile } from "node:fs/promises";
import { expect, test } from "@playwright/test";
import { createDraft, createOrganization, emailLink, newEmail, openTab, publish, register, signIn, visitor } from "./helpers";

test("a visitor registers without an account, receives tickets and cancels", async ({ request, browser }) => {
  const page = await visitor(browser);
  const email = newEmail("tickets");
  await register(page, request, "Amira", email);
  await signIn(page, email);
  await createOrganization(page, "Booking Org");
  await createDraft(page, `Forum ${Date.now()}`);
  const address = await publish(page);

  await page.getByRole("link", { name: "Add tickets" }).click();
  await page.getByRole("button", { name: "Add a ticket" }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("Name").fill("Entrée");
  await dialog.getByLabel("Quantity").fill("2");
  await dialog.getByRole("button", { name: "Add a ticket" }).click();
  await expect(page.getByText("0 of 2 booked")).toBeVisible();

  const guest = await visitor(browser);
  const guestEmail = newEmail("guest");
  await guest.goto(address);
  await guest.getByRole("link", { name: "S’inscrire" }).first().click();
  await guest.getByRole("button", { name: "Un de plus" }).click();
  await guest.getByLabel("Nom complet").fill("Sami Trabelsi");
  await guest.getByLabel("Adresse e-mail").fill(guestEmail);
  await guest.getByLabel("Personne 2, Entrée").fill("Nour Gharbi");
  await guest.getByRole("button", { name: "Confirmer 2 billets" }).click();
  await expect(guest.getByText(`Les billets ont aussi été envoyés à ${guestEmail}.`)).toBeVisible();
  await expect(guest.getByRole("img", { name: /QR code/ })).toHaveCount(2);

  // The event only exists in French, so its visitors read French whatever their browser asks.
  // The link of the email opens the same page, and the ticket can be kept as a picture.
  const link = await emailLink(request, guestEmail, "/booking/");
  await guest.goto(link);
  const [file] = await Promise.all([guest.waitForEvent("download"), guest.getByRole("button", { name: "Télécharger le billet" }).first().click()]);
  const picture = await readFile(await file.path());
  expect(picture.subarray(1, 4).toString()).toBe("PNG");
  expect(picture.length).toBeGreaterThan(5000);
  const wrong = await guest.goto(link.replace(/token=./, "token=~"));
  expect(wrong!.status()).toBe(404);

  const late = await visitor(browser);
  await late.goto(address);
  await expect(late.getByRole("region", { name: "Billets" })).toContainText("Complet");

  await openTab(page, "Participants");
  await page.getByLabel("Search a name, email or reference").fill("Nour");
  await expect(page.getByRole("heading", { name: "Sami Trabelsi" })).toBeVisible();

  await guest.goto(link);
  await guest.getByRole("button", { name: "Annuler mon inscription" }).click();
  await guest.getByRole("dialog").getByRole("button", { name: "Annuler mon inscription" }).click();
  await expect(guest.getByText("Cette inscription est annulée.")).toBeVisible();
  await late.reload();
  await expect(late.getByRole("button", { name: "Confirmer mon inscription" })).toBeVisible();
  await page.reload();
  await expect(page.getByText("Cancelled by the participant")).toBeVisible();
});
