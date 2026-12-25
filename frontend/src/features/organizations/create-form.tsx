"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useForm } from "react-hook-form";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { SelectField, TextField } from "@/components/ui/field";
import { requestData } from "@/lib/api";
import { useSubmit } from "@/lib/form";
import { createOrganizationSchema } from "@/lib/schemas";
import { organizationTypes, type Organization, type OrganizationType } from "@/lib/types";

export function CreateOrganizationForm() {
  const t = useTranslations();
  const router = useRouter();
  const form = useForm({
    resolver: zodResolver(createOrganizationSchema),
    defaultValues: { name: "", type: "company" as OrganizationType },
  });
  const { onSubmit, errorMessage, pending } = useSubmit(form, async (values) => {
    const organization = await requestData<Organization>("/organizations", { method: "POST", body: values });
    router.push(`/organizations/${organization.id}`);
    router.refresh();
  });
  return (
    <form onSubmit={onSubmit} noValidate className="grid max-w-md gap-5">
      {errorMessage && <Alert tone="danger">{errorMessage}</Alert>}
      <TextField
        label={t("organization.name")}
        autoComplete="organization"
        error={form.formState.errors.name}
        {...form.register("name")}
      />
      <SelectField label={t("organization.type")} error={form.formState.errors.type} {...form.register("type")}>
        {organizationTypes.map((type) => (
          <option key={type} value={type}>
            {t(`organization_types.${type}`)}
          </option>
        ))}
      </SelectField>
      <Button type="submit" pending={pending} className="justify-self-start">
        {t("organization.create.submit")}
      </Button>
    </form>
  );
}
