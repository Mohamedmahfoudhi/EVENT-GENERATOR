import { expect, test } from "@playwright/test";
import { createDraft, createOrganization, newEmail, publish, register, signIn, visitor } from "./helpers";

test("pages only run their own scripts, and search engines find public events", async ({ request, browser }) => {
  const page = await visitor(browser);
  const refused: string[] = [];
  page.on("console", (m) => /Content.Security.Policy|Refused to/i.test(m.text()) && refused.push(`${page.url()} ${m.text()}`));
  const email = newEmail("robots");
  await register(page, request, "Amira", email);
  await signIn(page, email);
  await createOrganization(page, "Search Org");
  const title = `Indexation ${Date.now()}`;
  await createDraft(page, title);
  const address = await publish(page);
  const base = page.url();
  for (const path of ["/website", "/tickets", "/check-in", "/details"]) {
    await page.goto(base + path);
    await expect(page.getByRole("heading", { level: 1, name: title })).toBeVisible();
  }

  const first = (await page.goto(address))!;
  const policy = first.headers()["content-security-policy"];
  const nonce = policy.match(/script-src 'self' 'nonce-([^']+)' 'strict-dynamic'(;|$)/)![1];
  expect(policy).toContain("frame-ancestors 'none'");
  expect((await page.goto(address))!.headers()["content-security-policy"]).not.toContain(nonce);
  await expect(page.getByRole("heading", { level: 1, name: title })).toBeVisible();
  const data = JSON.parse((await page.locator('script[type="application/ld+json"]').textContent())!);
  expect(data).toMatchObject({ "@type": "Event", name: title });
  expect(new Date(data.startDate).toISOString()).toBe("2030-03-10T08:00:00.000Z");
  // A script without the nonce, as an attacker would add it, does not run.
  await page.evaluate(() => {
    const image = document.createElement("div");
    image.innerHTML = '<img src="data:," onerror="window.attacked = true">';
    document.body.append(image);
  });
  await page.waitForTimeout(300);
  expect(await page.evaluate(() => "attacked" in window)).toBe(false);
  expect(refused.filter((m) => !/inline event handler/i.test(m))).toEqual([]);

  const sitemap = await request.get("/sitemap.xml");
  expect(await sitemap.text()).toContain(address);
  const robots = await (await request.get("/robots.txt")).text();
  expect(robots).toContain("Disallow: /organizations/");
  expect(robots).toMatch(/Sitemap: https?:.*\/sitemap\.xml/);
});
