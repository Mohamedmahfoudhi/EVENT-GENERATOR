import { deflateSync, crc32 } from "node:zlib";
import { expect, test } from "@playwright/test";
import { createOrganization, emailLink, newEmail, password, register, signIn, visitor } from "./helpers";

/** A plain 64x64 PNG. */
function png() {
  const chunk = (type: string, data: Buffer) => {
    const body = Buffer.concat([Buffer.from(type), data]);
    const out = Buffer.alloc(body.length + 8);
    out.writeUInt32BE(data.length, 0);
    body.copy(out, 4);
    out.writeUInt32BE(crc32(body), body.length + 4);
    return out;
  };
  const header = Buffer.from([0, 0, 0, 64, 0, 0, 0, 64, 8, 0, 0, 0, 0]);
  return Buffer.concat([
    Buffer.from("89504e470d0a1a0a", "hex"),
    chunk("IHDR", header),
    chunk("IDAT", deflateSync(Buffer.alloc(65 * 64))),
    chunk("IEND", Buffer.alloc(0)),
  ]);
}

test("an organization is created and its team joins by invitation", async ({ request, browser }) => {
  const page = await visitor(browser);
  const admin = newEmail("admin");
  const guest = newEmail("guest");
  await register(page, request, "Amira Ben Salah", admin);
  await signIn(page, admin);
  await createOrganization(page, "ATIC Tunis");

  // Profile and logo
  await page.getByRole("link", { name: "Organization", exact: true }).click();
  await page.getByLabel("Contact email").fill("contact@atic.tn");
  await page.getByLabel("Phone").fill("+216 71 123 456");
  await page.getByRole("button", { name: "Save changes" }).click();
  await expect(page.getByText("Changes saved")).toBeVisible();
  await page.getByLabel("Choose an image").setInputFiles({ name: "logo.png", mimeType: "image/png", buffer: png() });
  await expect(page.getByText("Logo updated")).toBeVisible();
  await expect(page.locator('main img[src*="/api/v1/files/"]')).toHaveJSProperty("naturalWidth", 64);
  await page.reload();
  await expect(page.getByLabel("Contact email")).toHaveValue("contact@atic.tn");

  // Invitation
  await page.getByRole("link", { name: "Team" }).click();
  await page.getByRole("button", { name: "Invite someone" }).click();
  await page.getByRole("dialog").getByLabel("Email address").fill(guest);
  await page.getByRole("button", { name: "Send the invitation" }).click();
  await expect(page.getByRole("heading", { name: "Pending invitations" })).toBeVisible();

  // The invited person creates an account from the email, without a second confirmation.
  const other = await visitor(browser);
  await other.goto(await emailLink(request, guest, "/invitations/accept"));
  await expect(other.getByRole("heading", { name: "Join ATIC Tunis" })).toBeVisible();
  await other.getByRole("button", { name: "Create an account" }).click();
  await other.getByLabel("Full name").fill("Sami Trabelsi");
  await other.getByLabel("Password").fill(password);
  await other.getByRole("button", { name: "Create my account" }).click();
  await expect(other.getByRole("heading", { level: 1, name: "ATIC Tunis" })).toBeVisible();
  await other.getByRole("link", { name: "Team" }).click();
  await expect(other.getByText("Amira Ben Salah")).toBeVisible();
  await expect(other.getByRole("button", { name: "Invite someone" })).toHaveCount(0);

  // The admin removes them and access ends at once.
  await page.reload();
  await page.getByRole("button", { name: "Remove" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Remove" }).click();
  await expect(page.getByText("Sami Trabelsi was removed")).toBeVisible();
  await other.reload();
  await expect(other.getByRole("heading", { name: "There is no door here" })).toBeVisible();
});

test("a forgotten password can be replaced", async ({ request, browser }) => {
  const page = await visitor(browser);
  const email = newEmail("reset");
  await register(page, request, "Leila", email);
  await page.getByRole("link", { name: "Forgot your password?" }).click();
  await expect(page.getByRole("heading", { name: "Forgot your password?" })).toBeVisible();
  await page.getByLabel("Email address").fill(email);
  await page.getByRole("button", { name: "Send the link" }).click();
  await expect(page.getByText(/a link is on its way/)).toBeVisible();
  await page.goto(await emailLink(request, email, "/reset-password"));
  await page.getByLabel("New password").fill("another-long-password");
  await page.getByRole("button", { name: "Change my password" }).click();
  await expect(page.getByText("Your password is changed.")).toBeVisible();
  await signIn(page, email, password);
  await expect(page.getByText("The email address or password is wrong.")).toBeVisible();
  await signIn(page, email, "another-long-password");
  await expect(page.getByRole("heading", { name: "Create your organization" })).toBeVisible();

  // Signing out closes access to private pages.
  await page.getByRole("button", { name: /Leila/ }).click();
  await page.getByRole("menuitem", { name: "Sign out" }).click();
  await expect(page.getByRole("heading", { name: "Sign in" })).toBeVisible();
  await page.goto("/account");
  await expect(page).toHaveURL(/\/login/);
});

test("the interface changes language and direction", async ({ page }) => {
  await page.goto("/login");
  await expect(page.locator("html")).toHaveAttribute("dir", "ltr");
  await page.getByLabel("Language").selectOption("ar");
  await expect(page.locator("html")).toHaveAttribute("dir", "rtl");
  await expect(page.locator("html")).toHaveAttribute("lang", "ar");
  await expect(page.getByRole("heading", { name: "تسجيل الدخول" })).toBeVisible();
  await page.goto("/register");
  await page.getByRole("combobox").selectOption("fr");
  await expect(page.getByRole("heading", { name: "Créez votre compte" })).toBeVisible();
});

test("an organization is invisible to other accounts", async ({ request, browser }) => {
  const page = await visitor(browser);
  const owner = newEmail("owner");
  const stranger = newEmail("stranger");
  await register(page, request, "Owner", owner);
  await signIn(page, owner);
  await createOrganization(page, "Private Org");
  const url = page.url();
  const other = await visitor(browser);
  await register(other, request, "Stranger", stranger);
  await signIn(other, stranger);
  await expect(other.getByRole("heading", { name: "Create your organization" })).toBeVisible();
  await other.goto(url);
  await expect(other.getByRole("heading", { name: "There is no door here" })).toBeVisible();
  await expect(other.getByText("Private Org")).toHaveCount(0);
});
