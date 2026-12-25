import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { apiError, me, mockApi, renderApp } from "@/test/render";
import { router } from "@/test/setup";
import { Invitation } from "./invitation";
import { LoginForm } from "./login-form";
import { RegisterForm } from "./register-form";

async function signIn() {
  await userEvent.type(screen.getByLabelText("Email address"), "amira@example.tn");
  await userEvent.type(screen.getByLabelText("Password"), "a-long-password");
  await userEvent.click(screen.getByRole("button", { name: "Sign in" }));
}

describe("LoginForm", () => {
  it("validates before calling the API", async () => {
    const fetch = mockApi({});
    renderApp(<LoginForm next="/dashboard" />);
    await userEvent.click(screen.getByRole("button", { name: "Sign in" }));
    expect(await screen.findAllByText("Fill in this field.")).toHaveLength(2);
    const email = screen.getByLabelText("Email address");
    expect(email).toHaveAttribute("aria-invalid", "true");
    expect(email).toHaveAccessibleDescription("Fill in this field.");
    expect(fetch).not.toHaveBeenCalled();
  });

  it("goes to the requested page", async () => {
    mockApi({ "POST /auth/login": { status: 204 }, "GET /auth/me": { body: { data: me() } } });
    renderApp(<LoginForm next="/account" />);
    await signIn();
    await expect.poll(() => router.replace.mock.calls).toEqual([["/account"]]);
  });

  it("explains a refusal", async () => {
    mockApi({ "POST /auth/login": apiError(401, "invalid_credentials") });
    renderApp(<LoginForm next="/dashboard" />);
    await signIn();
    expect(await screen.findByRole("alert")).toHaveTextContent("The email address or password is wrong.");
    expect(router.replace).not.toHaveBeenCalled();
  });

  it("offers a new confirmation email", async () => {
    mockApi({ "POST /auth/login": apiError(403, "email_not_verified"), "POST /auth/resend-verification": { status: 202 } });
    renderApp(<LoginForm next="/dashboard" />);
    await signIn();
    await userEvent.click(await screen.findByRole("button", { name: "Send the confirmation email again" }));
    expect(await screen.findByText(/a new email is on its way/)).toBeVisible();
  });
});

describe("RegisterForm", () => {
  it("shows API field errors on their field", async () => {
    mockApi({ "POST /auth/register": apiError(422, "validation_failed", [{ field: "password", code: "password_is_email" }]) });
    renderApp(<RegisterForm />);
    await userEvent.type(screen.getByLabelText("Full name"), "Amira");
    await userEvent.type(screen.getByLabelText("Email address"), "amira@example.tn");
    await userEvent.type(screen.getByLabelText("Password"), "amira@example.tn");
    await userEvent.click(screen.getByRole("button", { name: "Create my account" }));
    expect(await screen.findByText("Your password cannot be your email address.")).toBeVisible();
  });
});

describe("Invitation", () => {
  const lookup = {
    body: { data: { organization_name: "ATIC", email: "amira@example.tn", role: "event_staff", expires_at: "2027-01-01T00:00:00Z" } },
  };
  it("lets the invited person join", async () => {
    mockApi({ "POST /invitations/lookup": lookup, "POST /invitations/accept": { body: { data: { organization_id: "org-9" } } } });
    renderApp(<Invitation token="t" signedInAs="amira@example.tn" />);
    await userEvent.click(await screen.findByRole("button", { name: "Join the team" }));
    await expect.poll(() => router.replace.mock.calls).toEqual([["/organizations/org-9"]]);
  });
  it("creates an account, signs in and joins in one step", async () => {
    const fetch = mockApi({
      "POST /invitations/lookup": lookup,
      "POST /auth/register": { status: 201, body: { data: { status: "active" } } },
      "POST /auth/login": { status: 204 },
      "GET /auth/me": { body: { data: me() } },
      "POST /invitations/accept": { body: { data: { organization_id: "org-9" } } },
    });
    renderApp(<Invitation token="t" signedInAs={null} />);
    await userEvent.click(await screen.findByRole("button", { name: "Create an account" }));
    expect(screen.getByLabelText("Email address")).toHaveValue("amira@example.tn");
    await userEvent.type(screen.getByLabelText("Full name"), "Amira");
    await userEvent.type(screen.getByLabelText("Password"), "a-long-password");
    await userEvent.click(screen.getByRole("button", { name: "Create my account" }));
    await expect.poll(() => router.replace.mock.calls).toEqual([["/organizations/org-9"]]);
    const login = fetch.mock.calls.find(([url]) => url.endsWith("/auth/login"));
    expect(JSON.parse(login![1]!.body as string)).toEqual({ email: "amira@example.tn", password: "a-long-password" });
  });
  it("does not offer to join with another account", async () => {
    mockApi({ "POST /invitations/lookup": lookup });
    renderApp(<Invitation token="t" signedInAs="other@example.tn" />);
    expect(await screen.findByText(/for another address/)).toBeVisible();
    expect(screen.queryByRole("button", { name: "Join the team" })).toBeNull();
  });
});
