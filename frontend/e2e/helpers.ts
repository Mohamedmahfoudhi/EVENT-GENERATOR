import { execFileSync } from "node:child_process";
import { deflateSync, crc32 } from "node:zlib";
import { expect, type APIRequestContext, type Browser, type Page } from "@playwright/test";

const mailpit = `http://localhost:${process.env.MAILPIT_UI_PORT ?? 8025}`;
export const password = "a-long-e2e-password";
export const newEmail = (name: string) => `${name}-${Date.now()}-${Math.floor(Math.random() * 1e6)}@example.tn`;

/**
 * Opens a page as a visitor with their own address. Sign-in and registration are limited per address,
 * so repeated runs from one machine would otherwise be refused.
 */
export async function visitor(browser: Browser): Promise<Page> {
  const byte = () => Math.floor(Math.random() * 254) + 1;
  const address = `198.18.${byte()}.${byte()}`; // range reserved for tests
  const context = await browser.newContext({ locale: "en-US", extraHTTPHeaders: { "X-Forwarded-For": address } });
  const page = await context.newPage();
  // Any error in a page fails the test, including text that differs between the server and the browser.
  page.on("pageerror", (error) => {
    throw new Error(`${page.url()}: ${error.message}`);
  });
  return page;
}

/** Reads the link of the newest email sent to an address. */
export async function emailLink(request: APIRequestContext, to: string, path: string): Promise<string> {
  let link = "";
  await expect
    .poll(
      async () => {
        const search = await request.get(`${mailpit}/api/v1/search`, { params: { query: `to:${to}` } });
        for (const { ID } of (await search.json()).messages) {
          const { Text } = await (await request.get(`${mailpit}/api/v1/message/${ID}`)).json();
          const url = (Text as string).match(/https?:\/\/\S+/)?.[0];
          if (url?.includes(path)) {
            link = new URL(url).pathname + new URL(url).search;
            return true;
          }
        }
        return false;
      },
      { timeout: 20_000, message: `email with ${path} for ${to}` },
    )
    .toBe(true);
  return link;
}

export async function register(page: Page, request: APIRequestContext, name: string, email: string) {
  await page.goto("/register");
  await page.getByLabel("Full name").fill(name);
  await page.getByLabel("Email address").fill(email);
  await page.getByLabel("Password").fill(password);
  await page.getByRole("button", { name: "Create my account" }).click();
  await expect(page.getByRole("heading", { name: "Check your email" })).toBeVisible();
  await page.goto(await emailLink(request, email, "/verify-email"));
  await page.getByRole("button", { name: "Confirm my address" }).click();
  await expect(page.getByText("Your address is confirmed.")).toBeVisible();
}

export async function signIn(page: Page, email: string, secret = password) {
  await page.getByLabel("Email address").fill(email);
  await page.getByLabel("Password").fill(secret);
  await page.getByRole("button", { name: "Sign in" }).click();
}

export async function createOrganization(page: Page, name: string) {
  await expect(page.getByRole("heading", { name: "Create your organization" })).toBeVisible();
  await page.getByLabel("Name").fill(name);
  await page.getByLabel("Type").selectOption("association");
  await page.getByRole("button", { name: "Create the organization" }).click();
  await expect(page.getByRole("heading", { level: 1, name })).toBeVisible();
}

/** A plain 64x64 PNG. */
export function png() {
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

/** Goes through the guided creation. The template is proposed from the category. */
export async function createDraft(page: Page, title: string, category = "Conference") {
  await page.getByRole("navigation", { name: "Main menu" }).getByRole("link", { name: "Events" }).click();
  await page.getByRole("link", { name: "Create an event" }).click();
  await page.getByLabel("Title", { exact: true }).fill(title);
  await page.getByLabel("Category").selectOption({ label: category });
  await page.getByLabel("Main language").selectOption("fr");
  await page.getByRole("button", { name: "Continue" }).click();
  await page.getByLabel("Starts").fill("2030-03-10T09:00");
  await page.getByLabel("Ends").fill("2030-03-10T17:00");
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(page.getByRole("radio", { name: new RegExp(`^${category}`) })).toBeChecked();
  await page.getByRole("button", { name: "Create the draft" }).click();
  await expect(page.getByRole("heading", { level: 1, name: title })).toBeVisible();
}

/** Fills in what a draft still needs, publishes it, and returns the path of its page. */
export async function publish(page: Page) {
  await page.getByRole("link", { name: "Name the venue" }).click();
  await page.getByLabel("Venue").fill("Cité de la culture");
  await page.getByLabel("City").fill("Tunis");
  await page.getByRole("button", { name: "Save changes" }).click();
  await expect(page.getByText("Changes saved")).toBeVisible();
  await page.getByRole("button", { name: "Publish" }).click();
  await expect(page.getByText("The event is now: Published")).toBeVisible();
  await openTab(page, "Overview");
  return new URL((await page.getByRole("link", { name: "Open", exact: true }).getAttribute("href"))!).pathname;
}

export const openTab = (page: Page, name: string) =>
  page.getByRole("navigation", { name: "Event sections" }).getByRole("link", { name, exact: true }).click();

/** Signs in a new Super Admin. The right can only be given from the server, as in production. */
export async function superAdmin(browser: Browser, request: APIRequestContext): Promise<Page> {
  const page = await visitor(browser);
  const email = newEmail("root");
  await register(page, request, "Leila Root", email);
  execFileSync("make", ["-s", "superadmin", `EMAIL=${email}`], { cwd: "..", stdio: "pipe" });
  await signIn(page, email);
  await expect(page.getByRole("heading", { name: "Create your organization" })).toBeVisible();
  return page;
}

/** Gives a plan to the organization whose page is open. */
export async function activatePlan(root: Page, organizationId: string, plan: string) {
  await root.goto(`/admin/organizations/${organizationId}`);
  await root.getByLabel("Plan", { exact: true }).selectOption({ label: plan });
  await root.getByRole("button", { name: "Activate this plan" }).click();
  await expect(root.getByText(`${plan} is active`)).toBeVisible();
}

export const organizationId = (page: Page) => page.url().match(/organizations\/([^/]+)/)![1];
