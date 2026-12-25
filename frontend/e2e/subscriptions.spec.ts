import { expect, test } from "@playwright/test";
import { createDraft, createOrganization, emailLink, newEmail, organizationId, publish, register, signIn, superAdmin, visitor } from "./helpers";

test("an organization reaches its limit, asks for a plan, and a Super Admin activates it", async ({ request, browser }) => {
  const page = await visitor(browser);
  const email = newEmail("plan");
  const name = `Plan Org ${Date.now()}`;
  await register(page, request, "Amira", email);
  await signIn(page, email);
  await createOrganization(page, name);
  const id = organizationId(page);
  await createDraft(page, "Premier");
  const address = await publish(page);
  await createDraft(page, "Second");
  await page.getByRole("link", { name: "Name the venue" }).click();
  await page.getByLabel("Venue").fill("Cité de la culture");
  await page.getByLabel("City").fill("Tunis");
  await page.getByRole("button", { name: "Save changes" }).click();
  await page.getByRole("button", { name: "Publish" }).click();
  await expect(page.getByText(/Your plan does not allow more published events/)).toBeVisible();

  await page.getByRole("link", { name: "Subscription" }).click();
  await expect(page.getByRole("heading", { name: "Free plan" })).toBeVisible();
  await expect(page.getByText("1 of 1")).toBeVisible();
  await page.getByRole("button", { name: "Ask for Pro" }).click();
  await page.getByLabel("Message").fill("Facture au nom de ATIC");
  await page.getByRole("button", { name: "Send the request" }).click();
  await expect(page.getByText(/Your request for the Pro plan is waiting/)).toBeVisible();

  const guest = await visitor(browser);
  await guest.goto(address);
  await expect(guest.getByText("Créé avec Instant Event")).toBeVisible();

  const root = await superAdmin(browser, request);
  await root.goto("/admin");
  const line = root.getByRole("listitem").filter({ hasText: name });
  await expect(line).toContainText("Facture au nom de ATIC");
  await line.getByRole("link", { name: "Open and activate" }).click();
  await expect(root.getByLabel("Plan", { exact: true })).toHaveValue(/.+/);
  await root.getByLabel("Last day").fill("2031-01-31");
  await root.getByLabel("Internal note").fill("Virement 42");
  await root.getByRole("button", { name: "Activate this plan" }).click();
  await expect(root.getByText("Pro is active")).toBeVisible();
  await expect(root.getByRole("heading", { name: "Pro plan" })).toBeVisible();
  await expect(root.getByText("Virement 42")).toBeVisible();

  await page.goto(await emailLink(request, email, `/organizations/${id}/subscription`));
  await expect(page.getByRole("heading", { name: "Pro plan" })).toBeVisible();
  await expect(page.getByText(/Active until January 31, 2031/)).toBeVisible();
  await page.getByRole("navigation", { name: "Main menu" }).getByRole("link", { name: "Events" }).click();
  await page.getByRole("link", { name: "Second" }).click();
  await page.getByRole("button", { name: "Publish" }).click();
  await expect(page.getByText("The event is now: Published")).toBeVisible();
  await guest.reload();
  await expect(guest.getByText("Créé avec Instant Event")).toHaveCount(0);

  // The organization is suspended: its team reads, but cannot change anything.
  await root.getByRole("button", { name: "Suspend" }).click();
  await root.getByRole("dialog").getByRole("button", { name: "Suspend" }).click();
  await expect(root.getByText("Organization suspended")).toBeVisible();
  await page.goto(`/organizations/${id}/events`);
  await expect(page.getByRole("link", { name: "Create an event" })).toHaveCount(0);
});

test("a Super Admin edits plans, finds users and is the only one to see the administration", async ({ request, browser }) => {
  const root = await superAdmin(browser, request);
  await root.goto("/admin/plans/new");
  const name = `Plan ${Date.now()}`;
  await root.getByLabel("Name (English)").fill(name);
  await root.getByLabel("Price per month, in dinars").fill("99,5");
  await root.getByLabel("Team members").fill("zero");
  await root.getByLabel("Offer this plan to organizations").uncheck(); // other journeys see the offered plans
  await root.getByRole("button", { name: "Save changes" }).click();
  await expect(root.getByText("Enter a number above zero, or leave it empty.")).toBeVisible();
  await root.getByLabel("Team members").fill("7");
  await root.getByRole("button", { name: "Save changes" }).click();
  const line = root.getByRole("listitem").filter({ hasText: name });
  await expect(line).toContainText("Team members: 7");
  await expect(line).toContainText("99.5 TND per month");

  const page = await visitor(browser);
  const email = newEmail("curious");
  await register(page, request, "Curious", email);
  await signIn(page, email);
  await expect(page.getByRole("heading", { name: "Create your organization" })).toBeVisible();
  await page.goto("/admin");
  await expect(page.getByRole("heading", { name: "Platform administration" })).toHaveCount(0);

  await root.getByRole("link", { name: "Users" }).click();
  await root.getByRole("searchbox").fill(email);
  await root.getByRole("button", { name: "Disable: Curious" }).click();
  await root.getByRole("dialog").getByRole("button", { name: "Disable" }).click();
  await expect(root.getByText("Account disabled")).toBeVisible();
  await page.goto("/account");
  await expect(page).toHaveURL(/\/login/);
});
