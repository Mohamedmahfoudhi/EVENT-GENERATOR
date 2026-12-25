import { writeFile } from "node:fs/promises";
import { chromium, expect, test } from "@playwright/test";
import { activatePlan, createDraft, createOrganization, newEmail, openTab, organizationId, publish, register, signIn, superAdmin, visitor } from "./helpers";

test("a ticket is scanned at the door, once, and appears in the numbers", async ({ request, browser, baseURL }, info) => {
  const page = await visitor(browser);
  const email = newEmail("door");
  await register(page, request, "Amira", email);
  await signIn(page, email);
  await createOrganization(page, "Door Org");
  await createDraft(page, `Accueil ${Date.now()}`);
  const address = await publish(page);
  await openTab(page, "Tickets");
  await page.getByRole("button", { name: "Add a ticket" }).click();
  await page.getByRole("dialog").getByLabel("Name").fill("Entrée");
  await page.getByRole("dialog").getByLabel("Quantity").fill("50");
  await page.getByRole("dialog").getByRole("button", { name: "Add a ticket" }).click();
  await expect(page.getByText("0 of 50 booked")).toBeVisible();

  const guest = await visitor(browser);
  await guest.goto(address);
  await guest.getByRole("button", { name: "Un de plus" }).click();
  await guest.getByLabel("Nom complet").fill("Sami Trabelsi");
  await guest.getByLabel("Adresse e-mail").fill(newEmail("sami"));
  await guest.getByLabel("Personne 2, Entrée").fill("Nour Gharbi");
  await guest.getByRole("button", { name: "Confirmer 2 billets" }).click();

  // The picture of the first ticket becomes the film of a camera: one gray frame of 640x480.
  const qr = guest.getByRole("img", { name: /Sami Trabelsi/ });
  await expect(qr).toBeVisible();
  const gray = await qr.evaluate((img: HTMLImageElement) => {
    const canvas = document.createElement("canvas");
    [canvas.width, canvas.height] = [640, 480];
    const pen = canvas.getContext("2d")!;
    pen.fillStyle = "white";
    pen.fillRect(0, 0, 640, 480);
    pen.imageSmoothingEnabled = false;
    pen.drawImage(img, 170, 90, 300, 300);
    return Array.from(pen.getImageData(0, 0, 640, 480).data.filter((_, i) => i % 4 === 0));
  });
  const film = info.outputPath("ticket.y4m");
  await writeFile(film, Buffer.concat([Buffer.from("YUV4MPEG2 W640 H480 F10:1 Ip A1:1 C420jpeg\nFRAME\n"), Buffer.from(gray), Buffer.alloc(320 * 240 * 2, 128)]));

  const phone = await chromium.launch({
    args: ["--use-fake-ui-for-media-stream", "--use-fake-device-for-media-stream", `--use-file-for-fake-video-capture=${film}`],
  });
  try {
    const context = await phone.newContext({ baseURL, locale: "en-US", storageState: await page.context().storageState(), viewport: { width: 390, height: 800 } });
    const door = await context.newPage();
    await door.goto(page.url().replace(/\/tickets$/, "/check-in"));
    await door.getByRole("button", { name: "Start the camera" }).click();
    await expect(door.getByText("Welcome")).toBeVisible();
    await expect(door.getByText("Sami Trabelsi")).toBeVisible();
    await expect(door.getByText("1 of 2 people have arrived")).toBeVisible();
    // The code is still in front of the camera, and must not be read again.
    await door.waitForTimeout(3500);
    await expect(door.getByText("Welcome")).toBeVisible();
    await door.getByRole("button", { name: "Stop" }).click();
    await door.getByRole("button", { name: "Start the camera" }).click();
    await expect(door.getByText("Already used")).toBeVisible();
    await door.getByRole("button", { name: "Stop" }).click();
    await door.getByLabel("Name, email or reference").fill("nour");
    await door.getByRole("button", { name: "Check in Nour Gharbi" }).click();
    await expect(door.getByText("2 of 2 people have arrived")).toBeVisible();
  } finally {
    await phone.close();
  }

  await openTab(page, "Participants");
  await expect(page.getByText(/^Arrived .*20/)).toHaveCount(2);
  const [file] = await Promise.all([page.waitForEvent("download"), page.getByRole("link", { name: "Download for Excel" }).click()]);
  expect(file.suggestedFilename()).toMatch(/^accueil-.*\.xlsx$/);
  await openTab(page, "Statistics");
  await expect(page.getByText("Statistics are not part of your plan.")).toBeVisible();
  await activatePlan(await superAdmin(browser, request), organizationId(page), "Pro");
  await page.reload();
  await expect(page.getByText("100% of the tickets")).toBeVisible();
  await expect(page.getByText("2 of 50 booked, 2 arrived")).toBeVisible();
});
