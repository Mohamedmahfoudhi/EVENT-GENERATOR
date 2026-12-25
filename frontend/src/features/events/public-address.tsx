"use client";

import { useQuery } from "@tanstack/react-query";
import { Check, Copy, ExternalLink, Pencil, Share2 } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import { useState } from "react";
import { toast } from "sonner";
import { Plaque } from "@/components/brand/plaque";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { TextField } from "@/components/ui/field";
import { requestData } from "@/lib/api";
import { useErrorMessage } from "@/lib/form";
import { copyText, nativeShare } from "@/lib/share";
import type { Event } from "@/lib/types";
import { useDebounced } from "@/lib/use-debounced";
import { useChangeEvent, useEvent } from "./api";
import { eventTitle } from "./format";

export function PublicAddress() {
  const t = useTranslations("address");
  const locale = useLocale();
  const { event, can } = useEvent();
  const [editing, setEditing] = useState(false);
  const url = event.public_url;
  const live = event.status !== "draft";

  const copy = async () => {
    if (await copyText(url)) toast.success(t("copied"));
    else toast.error(t("copy_failed", { url }));
  };
  const share = async () => {
    if (!(await nativeShare(eventTitle(event, locale), url))) await copy();
  };

  return (
    <section aria-labelledby="address" className="max-w-xl">
      <h2 id="address" className="text-xl">
        {t("title")}
      </h2>
      <p className="mt-1 text-muted">{live ? t(`visibility_${event.visibility}`) : t("not_live")}</p>
      <div className="mt-5">
        <Plaque slug={event.slug} label={t("label")} host={new URL(url).host} />
      </div>
      <div className="mt-4 flex flex-wrap gap-2">
        <Button variant="secondary" size="sm" onClick={copy}>
          <Copy aria-hidden className="size-4" />
          {t("copy")}
        </Button>
        {live && (
          <>
            <Button variant="secondary" size="sm" onClick={share}>
              <Share2 aria-hidden className="size-4" />
              {t("share")}
            </Button>
            <Button asChild variant="secondary" size="sm">
              <a href={url} target="_blank" rel="noreferrer">
                <ExternalLink aria-hidden className="size-4 rtl:-scale-x-100" />
                {t("open")}
              </a>
            </Button>
          </>
        )}
        {can("events.slug") && (
          <Button variant="ghost" size="sm" onClick={() => setEditing(true)}>
            <Pencil aria-hidden className="size-4" />
            {t("edit")}
          </Button>
        )}
      </div>
      <Dialog open={editing} onOpenChange={setEditing} title={t("edit")} description={t("edit_body")}>
        <SlugForm event={event} onDone={() => setEditing(false)} />
      </Dialog>
    </section>
  );
}

type SlugCheck = { slug: string; available: boolean; reason?: "invalid" | "reserved" | "taken"; suggestion?: string };

function SlugForm({ event, onDone }: { event: Event; onDone: () => void }) {
  const t = useTranslations("address");
  const common = useTranslations("common");
  const message = useErrorMessage();
  const [slug, setSlug] = useState(event.slug);
  const settled = useDebounced(slug);
  const changed = slug !== event.slug;
  const check = useQuery({
    queryKey: ["slug", event.id, settled],
    queryFn: ({ signal }) =>
      requestData<SlugCheck>(`/events/${event.id}/slug-check?slug=${encodeURIComponent(settled)}`, { signal }),
    enabled: settled !== event.slug && settled !== "",
    staleTime: 0,
  });
  const save = useChangeEvent(event, () => requestData<Event>(`/events/${event.id}/slug`, { method: "PATCH", body: { slug } }));
  const result = changed && settled === slug ? check.data : undefined;

  return (
    <form
      noValidate
      className="grid gap-5"
      onSubmit={(e) => {
        e.preventDefault();
        if (!changed) return onDone();
        save.mutate(undefined, {
          onSuccess: () => {
            toast.success(t("changed"));
            onDone();
          },
        });
      }}
    >
      {save.isError && <Alert tone="danger">{message(save.error)}</Alert>}
      <div className="grid gap-2">
        <TextField
          label={t("slug")}
          hint={t("slug_hint")}
          dir="ltr"
          autoCapitalize="none"
          autoComplete="off"
          spellCheck={false}
          value={slug}
          onChange={(e) => setSlug(e.target.value.toLowerCase().replace(/\s+/g, "-"))}
        />
        <div aria-live="polite" className="min-h-6 text-sm">
          {result?.available && (
            <p className="flex items-center gap-1.5 text-success">
              <Check aria-hidden className="size-4" />
              {t("available")}
            </p>
          )}
          {result?.reason && (
            <p className="text-danger">
              {t(`reason_${result.reason}`)}{" "}
              {result.suggestion && (
                <button type="button" className="text-door underline" onClick={() => setSlug(result.suggestion!)}>
                  {t("use", { slug: result.suggestion })}
                </button>
              )}
            </p>
          )}
        </div>
      </div>
      <Button type="submit" pending={save.isPending} disabled={changed && !result?.available}>
        {common("save")}
      </Button>
    </form>
  );
}
