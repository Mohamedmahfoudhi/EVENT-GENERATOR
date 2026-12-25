"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { TextField } from "@/components/ui/field";
import { PageHeader, Section } from "@/components/ui/section";
import { Skeleton } from "@/components/ui/skeleton";
import { ApiError, requestData } from "@/lib/api";
import { useErrorMessage } from "@/lib/form";
import type { Settings } from "@/lib/types";
import { TextFields } from "./text-fields";

const key = ["admin", "settings"];

export function PlatformSettings() {
  const t = useTranslations("admin.settings");
  const message = useErrorMessage();
  const { data, error } = useQuery({ queryKey: key, queryFn: ({ signal }) => requestData<Settings>("/settings", { signal }) });
  return (
    <>
      <PageHeader title={t("title")} />
      {error ? <Alert tone="danger">{message(error)}</Alert> : data ? <Form settings={data} /> : <Skeleton className="h-96" />}
    </>
  );
}

function Form({ settings }: { settings: Settings }) {
  const t = useTranslations("admin.settings");
  const common = useTranslations("common");
  const message = useErrorMessage();
  const client = useQueryClient();
  const router = useRouter();
  const [draft, setDraft] = useState(settings);
  const save = useMutation({
    mutationFn: () => requestData<Settings>("/admin/settings", { method: "PUT", body: draft }),
    onSuccess: (saved) => {
      client.setQueryData(key, saved);
      toast.success(common("saved"));
      router.refresh(); // the announcement is above this page too
    },
  });
  const wrongEmail = save.error instanceof ApiError && save.error.fields.some((f) => f.field === "support_email");
  return (
    <form
      noValidate
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate();
      }}
    >
      <Section title={t("support")} description={t("support_body")}>
        <TextField
          label={t("support_email")}
          type="email"
          dir="ltr"
          error={wrongEmail ? { message: "email" } : undefined}
          value={draft.support_email}
          onChange={(e) => setDraft({ ...draft, support_email: e.target.value })}
        />
      </Section>
      <Section title={t("accounts")} description={t("accounts_body")}>
        <label className="flex items-center gap-3">
          <input
            type="checkbox"
            className="size-4 accent-door"
            checked={draft.registrations_open}
            onChange={(e) => setDraft({ ...draft, registrations_open: e.target.checked })}
          />
          {t("open")}
        </label>
      </Section>
      <Section title={t("announcement")} description={t("announcement_body")}>
        <TextFields label={t("text")} maxLength={300} value={draft.announcement} onChange={(announcement) => setDraft({ ...draft, announcement })} />
        {save.error && !wrongEmail && <Alert tone="danger">{message(save.error)}</Alert>}
        <Button type="submit" pending={save.isPending} className="justify-self-start">
          {common("save")}
        </Button>
      </Section>
    </form>
  );
}
