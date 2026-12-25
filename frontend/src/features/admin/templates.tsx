"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { notFound, useParams, useRouter, useSearchParams } from "next/navigation";
import { useLocale, useTranslations } from "next-intl";
import { useState } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { SelectField, TextField } from "@/components/ui/field";
import { PageHeader } from "@/components/ui/section";
import { Skeleton } from "@/components/ui/skeleton";
import { useTemplates } from "@/features/design/api";
import { contrastProblems } from "@/features/design/design";
import { DesignControls } from "@/features/design/design-controls";
import { DesignLayout } from "@/features/design/design-layout";
import { useSample } from "@/features/design/sample";
import { direction, localeNames, locales } from "@/i18n/config";
import { ApiError, requestData } from "@/lib/api";
import { useErrorMessage } from "@/lib/form";
import { categories, type Template } from "@/lib/types";

export function TemplateList() {
  const t = useTranslations();
  const locale = useLocale();
  const message = useErrorMessage();
  const templates = useTemplates(true);
  return (
    <>
      <PageHeader title={t("admin.templates.title")} description={t("admin.templates.body")} />
      {templates.error ? (
        <Alert tone="danger">{message(templates.error)}</Alert>
      ) : !templates.data ? (
        <Skeleton className="h-64" />
      ) : (
        <ul className="border-t border-line">
          {templates.data.map((x) => (
            <li key={x.id} className="flex flex-wrap items-center gap-x-6 gap-y-2 border-b border-line py-4">
              <div className="min-w-0 flex-1 basis-64">
                <Link href={`/admin/templates/${x.id}`} className="font-medium hover:text-door hover:underline">
                  {x.name[locale] ?? x.key}
                </Link>
                <span className="block text-sm text-muted">{x.description[locale]}</span>
              </div>
              <span className="text-sm text-muted">{x.active ? t("admin.templates.offered") : t("admin.templates.hidden")}</span>
              <Button asChild variant="ghost" size="sm">
                <Link href={`/admin/templates/new?from=${x.id}`}>{t("admin.templates.duplicate")}</Link>
              </Button>
            </li>
          ))}
        </ul>
      )}
    </>
  );
}

/** Edits a template, or creates one from a copy of another. */
export function TemplateEditor() {
  const { templateId } = useParams<{ templateId: string }>();
  const source = useSearchParams().get("from");
  const message = useErrorMessage();
  const templates = useTemplates(true);
  if (templates.error) return <Alert tone="danger">{message(templates.error)}</Alert>;
  if (!templates.data) return <Skeleton className="h-96" />;
  const isNew = templateId === "new";
  const template = isNew
    ? (templates.data.find((x) => x.id === source) ?? templates.data[0])
    : templates.data.find((x) => x.id === templateId);
  if (!template) notFound();
  return <Editor key={templateId} template={template} isNew={isNew} />;
}

function Editor({ template, isNew }: { template: Template; isNew: boolean }) {
  const t = useTranslations();
  const message = useErrorMessage();
  const router = useRouter();
  const client = useQueryClient();
  const sample = useSample();
  const uiLocale = useLocale();
  const [draft, setDraft] = useState(() => (isNew ? { ...template, key: "", active: false } : template));
  const save = useMutation({
    mutationFn: () => {
      const { key, category, name, description, config, position, active } = draft;
      const body = { key, category, name, description, config, position, active };
      return isNew
        ? requestData<Template>("/admin/templates", { method: "POST", body })
        : requestData<Template>(`/admin/templates/${template.id}`, { method: "PUT", body });
    },
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: ["templates"] });
      toast.success(t("common.saved"));
      router.push("/admin/templates");
    },
  });
  const fieldError = (name: string) => {
    const found = save.error instanceof ApiError ? save.error.fields.find((f) => f.field === name) : undefined;
    return found && { message: found.code };
  };
  return (
    <>
      <PageHeader title={isNew ? t("admin.templates.new") : (template.name[uiLocale] ?? template.key)} />
      <DesignLayout
        data={sample(draft.config)}
        locales={[uiLocale]}
        controls={
          <>
            {save.error && (
              <div className="mb-4">
                <Alert tone="danger">{message(save.error)}</Alert>
              </div>
            )}
            <div className="mb-6 grid gap-4">
              {locales.map((l) => (
                <TextField
                  key={l}
                  label={`${t("admin.templates.name")} (${localeNames[l]})`}
                  dir={direction(l)}
                  maxLength={80}
                  error={l === "en" ? fieldError("name") : undefined}
                  value={draft.name[l] ?? ""}
                  onChange={(e) => setDraft({ ...draft, name: { ...draft.name, [l]: e.target.value } })}
                />
              ))}
              {locales.map((l) => (
                <TextField
                  key={l}
                  label={`${t("event.description")} (${localeNames[l]})`}
                  dir={direction(l)}
                  maxLength={300}
                  value={draft.description[l] ?? ""}
                  onChange={(e) => setDraft({ ...draft, description: { ...draft.description, [l]: e.target.value } })}
                />
              ))}
              <TextField
                label={t("admin.templates.key")}
                hint={t("admin.templates.key_hint")}
                dir="ltr"
                error={fieldError("key")}
                value={draft.key}
                onChange={(e) => setDraft({ ...draft, key: e.target.value })}
              />
              <SelectField
                label={t("event.category")}
                value={draft.category}
                onChange={(e) => setDraft({ ...draft, category: e.target.value as Template["category"] })}
              >
                {categories.map((c) => (
                  <option key={c} value={c}>
                    {t(`categories.${c}`)}
                  </option>
                ))}
              </SelectField>
              <TextField
                label={t("admin.templates.position")}
                type="number"
                min={0}
                value={draft.position}
                onChange={(e) => setDraft({ ...draft, position: Math.max(0, Number(e.target.value)) })}
              />
              <label className="flex items-center gap-3">
                <input
                  type="checkbox"
                  className="size-4 accent-door"
                  checked={draft.active}
                  onChange={(e) => setDraft({ ...draft, active: e.target.checked })}
                />
                {t("admin.templates.active")}
              </label>
            </div>
            <DesignControls value={draft.config} onChange={(config) => setDraft({ ...draft, config })} locales={[...locales]} />
          </>
        }
        actions={
          <>
            <Button pending={save.isPending} disabled={contrastProblems(draft.config.theme).length > 0} onClick={() => save.mutate()}>
              {t("common.save")}
            </Button>
            <Button asChild variant="ghost">
              <Link href="/admin/templates">{t("common.cancel")}</Link>
            </Button>
          </>
        }
      />
    </>
  );
}
