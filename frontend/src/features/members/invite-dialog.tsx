"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useTranslations } from "next-intl";
import { useForm, useWatch } from "react-hook-form";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { SelectField, TextField } from "@/components/ui/field";
import { request } from "@/lib/api";
import { useSubmit } from "@/lib/form";
import { inviteSchema } from "@/lib/schemas";
import { roles, type Role } from "@/lib/types";
import { useTeamMutation } from "./api";

type Props = { orgId: string; open: boolean; onOpenChange: (open: boolean) => void };

export function InviteDialog({ orgId, open, onOpenChange }: Props) {
  const t = useTranslations("members");
  return (
    <Dialog open={open} onOpenChange={onOpenChange} title={t("invite")} description={t("invite_body")}>
      <InviteForm orgId={orgId} onDone={() => onOpenChange(false)} />
    </Dialog>
  );
}

function InviteForm({ orgId, onDone }: { orgId: string; onDone: () => void }) {
  const t = useTranslations();
  const form = useForm({ resolver: zodResolver(inviteSchema), defaultValues: { email: "", role: "event_manager" as Role } });
  const role = useWatch({ control: form.control, name: "role" });
  const invite = useTeamMutation(orgId, (body: { email: string; role: Role }) =>
    request(`/organizations/${orgId}/invitations`, { method: "POST", body }),
  );
  const { onSubmit, errorMessage, pending } = useSubmit(form, async (values) => {
    await invite.mutateAsync(values);
    toast.success(t("members.sent", { email: values.email }));
    onDone();
  });
  return (
    <form onSubmit={onSubmit} noValidate className="grid gap-5">
      {errorMessage && <Alert tone="danger">{errorMessage}</Alert>}
      <TextField
        label={t("auth.email")}
        type="email"
        dir="ltr"
        autoComplete="off"
        error={form.formState.errors.email}
        {...form.register("email")}
      />
      <SelectField label={t("members.role")} hint={t(`role_descriptions.${role}`)} {...form.register("role")}>
        {roles.map((r) => (
          <option key={r} value={r}>
            {t(`roles.${r}`)}
          </option>
        ))}
      </SelectField>
      <Button type="submit" pending={pending}>
        {t("members.send")}
      </Button>
    </form>
  );
}
