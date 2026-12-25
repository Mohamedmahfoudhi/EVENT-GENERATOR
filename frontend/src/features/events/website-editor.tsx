"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useLocale, useTranslations } from "next-intl";
import { useEffect, useState } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { Skeleton } from "@/components/ui/skeleton";
import { useTemplates } from "@/features/design/api";
import { applyTemplate, contrastProblems } from "@/features/design/design";
import { DesignControls } from "@/features/design/design-controls";
import { DesignLayout } from "@/features/design/design-layout";
import { languages } from "@/features/site/languages";
import { requestData } from "@/lib/api";
import { useErrorMessage } from "@/lib/form";
import type { EventPage, SiteData, Template } from "@/lib/types";
import { useEvent } from "./api";

export function WebsiteEditor() {
  const t = useTranslations("event");
  const message = useErrorMessage();
  const { event, editable } = useEvent();
  const load = <T,>(name: string) => ({
    queryKey: [name, event.id, event],
    queryFn: ({ signal }: { signal: AbortSignal }) => requestData<T>(`/events/${event.id}/${name}`, { signal }),
    // The form keeps its own copy, so a new answer must not replace it while someone works.
    staleTime: 0,
    refetchOnWindowFocus: false,
  });
  const page = useQuery(load<EventPage>("page"));
  const site = useQuery(load<SiteData>("preview"));
  const error = page.error ?? site.error;
  if (error) return <Alert tone="danger">{message(error)}</Alert>;
  if (!editable) return <Alert>{t("over")}</Alert>;
  if (!page.data || !site.data || page.isFetching || site.isFetching) return <Skeleton className="h-96" />;
  return <Editor page={page.data} site={site.data} />;
}

function Editor({ page, site }: { page: EventPage; site: SiteData }) {
  const t = useTranslations();
  const message = useErrorMessage();
  const client = useQueryClient();
  const { event } = useEvent();
  const [saved, setSaved] = useState(page);
  const [draft, setDraft] = useState(page);
  const [images, setImages] = useState(site.images);
  const [choosing, setChoosing] = useState(false);
  const dirty = JSON.stringify(draft) !== JSON.stringify(saved);
  const save = useMutation({
    mutationFn: () =>
      requestData<EventPage>(`/events/${event.id}/page`, {
        method: "PUT",
        body: { template_id: draft.template_id, config: draft.config },
      }),
    onSuccess: (result) => {
      setSaved(result);
      setDraft(result);
      client.removeQueries({ queryKey: ["page", event.id], type: "inactive" });
      toast.success(t("common.saved"));
    },
    onError: (error) => toast.error(message(error)),
  });

  useEffect(() => {
    if (!dirty) return;
    const warn = (e: BeforeUnloadEvent) => e.preventDefault();
    window.addEventListener("beforeunload", warn);
    return () => window.removeEventListener("beforeunload", warn);
  }, [dirty]);

  const locales = languages(event);
  return (
    <>
      <DesignLayout
        data={{ ...site, page: draft.config, images }}
        locales={locales}
        controls={
          <>
            <Button variant="secondary" size="sm" className="mb-4" onClick={() => setChoosing(true)}>
              {t("design.change_template")}
            </Button>
            <DesignControls
              value={draft.config}
              onChange={(config) => setDraft({ ...draft, config })}
              locales={locales}
              images={{
                uploadTo: `/events/${event.id}/images`,
                known: images,
                onUpload: (image) => setImages((known) => ({ ...known, [image.id]: image })),
              }}
            />
          </>
        }
        actions={
          <>
            <Button
              pending={save.isPending}
              disabled={!dirty || contrastProblems(draft.config.theme).length > 0}
              onClick={() => save.mutate()}
            >
              {t("common.save")}
            </Button>
            {dirty && (
              <Button variant="ghost" onClick={() => setDraft(saved)}>
                {t("design.discard")}
              </Button>
            )}
          </>
        }
      />
      <Dialog
        open={choosing}
        onOpenChange={setChoosing}
        title={t("design.change_template")}
        description={t("design.change_template_body")}
      >
        <TemplateChoice
          current={draft.template_id}
          onChoose={(template) => {
            setDraft({ ...draft, template_id: template.id, config: applyTemplate(draft.config, template.config) });
            setChoosing(false);
          }}
        />
      </Dialog>
    </>
  );
}

function TemplateChoice({ current, onChoose }: { current: string | null; onChoose: (template: Template) => void }) {
  const locale = useLocale();
  const message = useErrorMessage();
  const templates = useTemplates();
  if (templates.error) return <Alert tone="danger">{message(templates.error)}</Alert>;
  if (!templates.data) return <Skeleton className="h-64" />;
  return (
    <ul className="border-t border-line">
      {templates.data.map((template) => (
        <li key={template.id} className="border-b border-line">
          <button
            type="button"
            aria-current={template.id === current || undefined}
            className="flex w-full items-center gap-4 py-3 text-start hover:text-door"
            onClick={() => onChoose(template)}
          >
            <span aria-hidden className="flex overflow-hidden rounded ring-1 ring-line">
              {[template.config.theme.background, template.config.theme.primary, template.config.theme.accent].map((color, i) => (
                <span key={i} className="h-9 w-4" style={{ background: color }} />
              ))}
            </span>
            <span>
              <span className="block font-medium">{template.name[locale] ?? template.key}</span>
              <span className="block text-sm text-muted">{template.description[locale]}</span>
            </span>
          </button>
        </li>
      ))}
    </ul>
  );
}
