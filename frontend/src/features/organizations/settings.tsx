"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useLocale, useTranslations } from "next-intl";
import { useMemo, useRef } from "react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { can } from "@/components/layout/session";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { SelectField, TextArea, TextField } from "@/components/ui/field";
import { Section } from "@/components/ui/section";
import { Skeleton } from "@/components/ui/skeleton";
import { requestData } from "@/lib/api";
import { useErrorMessage, useSubmit } from "@/lib/form";
import { organizationSchema } from "@/lib/schemas";
import { organizationTypes, type Organization } from "@/lib/types";
import { useChangeOrganization, useMembership, useOrganization } from "./api";
import { OrganizationMark } from "./organization-mark";

const countries = ["TN", "DZ", "LY", "MA", "EG", "FR", "IT", "DE", "BE", "CH", "CA"];

export function OrganizationSettings() {
  const t = useTranslations("organization");
  const membership = useMembership();
  const { data, error } = useOrganization(membership.organization_id);
  const message = useErrorMessage();
  if (error) return <Alert tone="danger">{message(error)}</Alert>;
  if (!data) return <Skeleton className="h-96" />;
  const editable = can(membership, "organization.update");
  return (
    <>
      {!editable && membership.status === "active" && (
        <div className="mb-8">
          <Alert>{t("read_only")}</Alert>
        </div>
      )}
      <Logo organization={data} editable={editable} />
      <ProfileForm organization={data} editable={editable} />
    </>
  );
}

function Logo({ organization, editable }: { organization: Organization; editable: boolean }) {
  const t = useTranslations("organization.logo");
  const input = useRef<HTMLInputElement>(null);
  const message = useErrorMessage();
  const path = `/organizations/${organization.id}/logo`;
  const change = useChangeOrganization(organization.id, (file: File | null) => {
    if (!file) return requestData<Organization>(path, { method: "DELETE" });
    const body = new FormData();
    body.append("file", file);
    return requestData<Organization>(path, { method: "PUT", body });
  });
  const save = (file: File | null) =>
    change.mutate(file, {
      onSuccess: () => toast.success(file ? t("updated") : t("removed")),
      onError: (error) => toast.error(message(error)),
    });
  return (
    <Section title={t("title")} description={t("body")}>
      <div className="flex flex-wrap items-center gap-4">
        <OrganizationMark name={organization.name} logoUrl={organization.logo_url} className="size-20 border border-line text-4xl" />
        {editable && (
          <>
            <input
              ref={input}
              type="file"
              accept="image/png,image/jpeg,image/webp"
              aria-label={t("upload")}
              className="hidden"
              onChange={(e) => {
                const file = e.target.files?.[0];
                e.target.value = ""; // lets the same file be chosen again after an error
                if (file) save(file);
              }}
            />
            <Button variant="secondary" size="sm" pending={change.isPending} onClick={() => input.current?.click()}>
              {organization.logo_url ? t("replace") : t("upload")}
            </Button>
            {organization.logo_url && (
              <Button variant="ghost" size="sm" disabled={change.isPending} onClick={() => save(null)}>
                {t("remove")}
              </Button>
            )}
          </>
        )}
      </div>
    </Section>
  );
}

function ProfileForm({ organization, editable }: { organization: Organization; editable: boolean }) {
  const t = useTranslations();
  const locale = useLocale();
  const { name, type, description, email, phone, website, address_line, city, postal_code, country } = organization;
  const form = useForm({
    resolver: zodResolver(organizationSchema),
    defaultValues: { name, type, description, email, phone, website, address_line, city, postal_code, country },
  });
  const change = useChangeOrganization(organization.id, (body: object) =>
    requestData<Organization>(`/organizations/${organization.id}`, { method: "PUT", body }),
  );
  const { onSubmit, errorMessage, pending } = useSubmit(form, async (values) => {
    await change.mutateAsync(values);
    form.reset(values);
    toast.success(t("common.saved"));
  });
  const countryOptions = useMemo(() => {
    const names = new Intl.DisplayNames([locale], { type: "region" });
    return [...new Set([...countries, country])].map((code) => ({ code, name: names.of(code) ?? code }));
  }, [locale, country]);
  const field = (key: Parameters<typeof form.register>[0]) => ({
    label: t(`organization.${key}`),
    error: form.formState.errors[key],
    ...form.register(key),
  });

  return (
    <form onSubmit={onSubmit} noValidate>
      <fieldset disabled={!editable} className="min-w-0">
        <Section title={t("organization.settings.identity")} description={t("organization.settings.identity_body")}>
          <TextField {...field("name")} />
          <SelectField {...field("type")}>
            {organizationTypes.map((value) => (
              <option key={value} value={value}>
                {t(`organization_types.${value}`)}
              </option>
            ))}
          </SelectField>
          <TextArea {...field("description")} />
        </Section>
        <Section title={t("organization.settings.contact")} description={t("organization.settings.contact_body")}>
          <TextField {...field("email")} type="email" dir="ltr" />
          <TextField {...field("phone")} type="tel" dir="ltr" />
          <TextField {...field("website")} type="url" dir="ltr" />
        </Section>
        <Section title={t("organization.settings.address")}>
          <TextField {...field("address_line")} />
          <div className="grid gap-5 sm:grid-cols-[1fr_9rem]">
            <TextField {...field("city")} />
            <TextField {...field("postal_code")} dir="ltr" />
          </div>
          <SelectField {...field("country")}>
            {countryOptions.map(({ code, name }) => (
              <option key={code} value={code}>
                {name}
              </option>
            ))}
          </SelectField>
        </Section>
      </fieldset>
      {editable && (
        <div className="sticky bottom-0 grid gap-3 border-t border-line bg-white/95 py-4">
          {errorMessage && <Alert tone="danger">{errorMessage}</Alert>}
          <Button type="submit" pending={pending} disabled={!form.formState.isDirty} className="justify-self-start">
            {t("common.save")}
          </Button>
        </div>
      )}
    </form>
  );
}
