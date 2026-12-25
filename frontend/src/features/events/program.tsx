"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { ArrowDown, ArrowUp } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import { useState, type ReactNode } from "react";
import { useForm, useWatch } from "react-hook-form";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { TextArea, TextField } from "@/components/ui/field";
import { ImageField } from "@/components/ui/image-field";
import { Skeleton } from "@/components/ui/skeleton";
import { direction, localeNames, locales, type Locale } from "@/i18n/config";
import { requestData } from "@/lib/api";
import { fromLocal, toLocal } from "@/lib/dates";
import { useFormat } from "@/i18n/use-format";
import { useErrorMessage, useSubmit } from "@/lib/form";
import type { Event, Program, Session, Speaker, Sponsor, Text } from "@/lib/types";
import { useEvent, useProgram } from "./api";
import { moveSpeaker, moveSponsor, programRequest, removeAt, removeSpeaker, replaceAt } from "./program-data";
import { sessionSchema, speakerSchema, sponsorSchema } from "./schemas";

type Kind = "session" | "speaker" | "sponsor";

export function ProgramEditor() {
  const t = useTranslations("program");
  const common = useTranslations("common");
  const message = useErrorMessage();
  const format = useFormat();
  const locale = useLocale();
  const client = useQueryClient();
  const { event, editable } = useEvent();
  const { data: program, error } = useProgram(event.id);
  const [open, setOpen] = useState<{ kind: Kind; index: number } | null>(null);
  const save = useMutation({
    mutationFn: (next: Program) =>
      requestData<Program>(`/events/${event.id}/program`, { method: "PUT", body: programRequest(next) }),
    onSuccess: (saved) => client.setQueryData(["program", event.id], saved),
  });
  if (error) return <Alert tone="danger">{message(error)}</Alert>;
  if (!program) return <Skeleton className="h-96" />;

  const text = (value: Text) => value[locale] ?? value[event.default_locale] ?? Object.values(value)[0] ?? "";
  const quickly = (next: Program) => save.mutate(next, { onError: (e) => toast.error(message(e)) });
  const submit = async (next: Program) => {
    await save.mutateAsync(next);
    setOpen(null);
    toast.success(common("saved"));
  };
  const time = (iso: string) => format.dateTime(new Date(iso), { hour: "2-digit", minute: "2-digit", hourCycle: "h23", timeZone: event.time_zone });
  const list = (kind: Kind, items: Omit<RowProps, "onEdit" | "editable" | "pending">[]) => (
    <List kind={kind} editable={editable} onAdd={() => setOpen({ kind, index: items.length })}>
      {items.map((item, index) => (
        <Row key={index} {...item} editable={editable} pending={save.isPending} onEdit={() => setOpen({ kind, index })} />
      ))}
    </List>
  );
  const mover = (count: number, index: number, move: (p: Program, from: number, to: number) => Program) => ({
    onUp: index > 0 ? () => quickly(move(program, index, index - 1)) : undefined,
    onDown: index < count - 1 ? () => quickly(move(program, index, index + 1)) : undefined,
  });

  return (
    <>
      {list(
        "speaker",
        program.speakers.map((s, i) => ({
          title: s.name,
          note: text(s.headline),
          image: s.photo?.url,
          onRemove: () => quickly(removeSpeaker(program, i)),
          ...mover(program.speakers.length, i, moveSpeaker),
        })),
      )}
      {list(
        "session",
        program.sessions.map((s, i) => ({
          title: text(s.title),
          note: `${format.dateTime(new Date(s.starts_at), { day: "numeric", month: "short", timeZone: event.time_zone })}, ${time(s.starts_at)} – ${time(s.ends_at)}`,
          onRemove: () => quickly({ ...program, sessions: removeAt(program.sessions, i) }),
        })),
      )}
      {list(
        "sponsor",
        program.sponsors.map((s, i) => ({
          title: s.name,
          note: s.website,
          image: s.logo?.url,
          onRemove: () => quickly({ ...program, sponsors: removeAt(program.sponsors, i) }),
          ...mover(program.sponsors.length, i, moveSponsor),
        })),
      )}
      <Dialog
        open={!!open}
        onOpenChange={(isOpen) => !isOpen && setOpen(null)}
        title={open ? t(`${open.kind}_form`) : ""}
        description={open ? t(`${open.kind}_form_body`) : ""}
      >
        {open?.kind === "speaker" && (
          <SpeakerForm
            event={event}
            value={program.speakers[open.index]}
            onSave={(s) => submit({ ...program, speakers: replaceAt(program.speakers, open.index, s) })}
          />
        )}
        {open?.kind === "session" && (
          <SessionForm
            event={event}
            speakers={program.speakers}
            value={program.sessions[open.index]}
            onSave={(s) => submit({ ...program, sessions: replaceAt(program.sessions, open.index, s) })}
          />
        )}
        {open?.kind === "sponsor" && (
          <SponsorForm
            event={event}
            value={program.sponsors[open.index]}
            onSave={(s) => submit({ ...program, sponsors: replaceAt(program.sponsors, open.index, s) })}
          />
        )}
      </Dialog>
    </>
  );
}

function List({ kind, editable, onAdd, children }: { kind: Kind; editable: boolean; onAdd: () => void; children: ReactNode[] }) {
  const t = useTranslations("program");
  return (
    <section className="mb-12">
      <div className="flex items-center justify-between gap-4">
        <h2 className="text-xl">{t(`${kind}s`)}</h2>
        {editable && (
          <Button variant="secondary" size="sm" onClick={onAdd}>
            {t(`add_${kind}`)}
          </Button>
        )}
      </div>
      {children.length ? (
        <ul className="mt-4 border-t border-line">{children}</ul>
      ) : (
        <p className="mt-4 border-t border-line pt-4 text-muted">{t(`no_${kind}s`)}</p>
      )}
    </section>
  );
}

type RowProps = {
  title: string;
  note: string;
  image?: string;
  editable: boolean;
  pending: boolean;
  onEdit: () => void;
  onRemove: () => void;
  onUp?: () => void;
  onDown?: () => void;
};

function Row({ title, note, image, editable, pending, onEdit, onRemove, onUp, onDown }: RowProps) {
  const t = useTranslations("program");
  return (
    <li className="flex flex-wrap items-center gap-x-4 gap-y-2 border-b border-line py-3">
      {image && (
        // eslint-disable-next-line @next/next/no-img-element
        <img src={image} alt="" className="size-10 rounded object-cover" />
      )}
      <div className="min-w-0 flex-1 basis-48">
        <span className="block font-medium">{title}</span>
        {note && <span className="block truncate text-sm text-muted">{note}</span>}
      </div>
      {editable && (
        <div className="flex items-center gap-1">
          {(onUp || onDown) && (
            <>
              <Button variant="ghost" size="sm" disabled={!onUp || pending} onClick={onUp} aria-label={t("up", { name: title })}>
                <ArrowUp aria-hidden className="size-4" />
              </Button>
              <Button variant="ghost" size="sm" disabled={!onDown || pending} onClick={onDown} aria-label={t("down", { name: title })}>
                <ArrowDown aria-hidden className="size-4" />
              </Button>
            </>
          )}
          <Button variant="ghost" size="sm" onClick={onEdit} aria-label={t("edit_item", { name: title })}>
            {t("edit")}
          </Button>
          <Button variant="ghost" size="sm" disabled={pending} onClick={onRemove} aria-label={t("remove_item", { name: title })}>
            {t("remove")}
          </Button>
        </div>
      )}
    </li>
  );
}

const languagesOf = (event: Event) =>
  // The main language first, because it is the one that must be filled in.
  [event.default_locale, ...locales.filter((l) => l !== event.default_locale && event.translations[l])];

/** Gives every language of the event a value, so that inputs stay controlled by the form. */
const fill = (event: Event, value?: Text): Text => Object.fromEntries(languagesOf(event).map((l) => [l, value?.[l] ?? ""]));

function useLocalizedLabel(event: Event) {
  const several = languagesOf(event).length > 1;
  return (label: string, locale: Locale) => (several ? `${label} (${localeNames[locale]})` : label);
}

type FormProps<T> = { event: Event; value?: T; onSave: (value: T) => Promise<void> };

function SpeakerForm({ event, value, onSave }: FormProps<Speaker>) {
  const t = useTranslations("program");
  const common = useTranslations("common");
  const label = useLocalizedLabel(event);
  const form = useForm<Speaker>({
    resolver: zodResolver(speakerSchema),
    defaultValues: {
      name: value?.name ?? "",
      headline: fill(event, value?.headline),
      bio: fill(event, value?.bio),
      photo: value?.photo ?? null,
    },
  });
  const photo = useWatch({ control: form.control, name: "photo" });
  const { onSubmit, errorMessage, pending } = useSubmit(form, onSave);
  const errors = form.formState.errors;
  return (
    <form onSubmit={onSubmit} noValidate className="grid gap-5">
      {errorMessage && <Alert tone="danger">{errorMessage}</Alert>}
      <TextField label={t("name")} error={errors.name} {...form.register("name")} />
      {languagesOf(event).map((l) => (
        <TextField
          key={l}
          label={label(t("headline"), l)}
          dir={direction(l)}
          error={errors.headline?.[l]}
          {...form.register(`headline.${l}`)}
        />
      ))}
      {languagesOf(event).map((l) => (
        <TextArea key={l} label={label(t("bio"), l)} dir={direction(l)} error={errors.bio?.[l]} {...form.register(`bio.${l}`)} />
      ))}
      <ImageField
        label={t("photo")}
        uploadTo={`/events/${event.id}/images`}
        value={photo}
        onChange={(image) => form.setValue("photo", image)}
      />
      <Button type="submit" pending={pending}>
        {common("save")}
      </Button>
    </form>
  );
}

function SessionForm({ event, speakers, value, onSave }: FormProps<Session> & { speakers: Speaker[] }) {
  const t = useTranslations("program");
  const labels = useTranslations("event");
  const common = useTranslations("common");
  const label = useLocalizedLabel(event);
  const zone = event.time_zone;
  const form = useForm({
    resolver: zodResolver(sessionSchema(event.default_locale)),
    defaultValues: {
      starts_at: toLocal(value?.starts_at ?? event.starts_at, zone),
      ends_at: value ? toLocal(value.ends_at, zone) : "",
      title: fill(event, value?.title),
      description: fill(event, value?.description),
      room: value?.room ?? "",
      speakers: value?.speakers.map(String) ?? [],
    },
  });
  const { onSubmit, errorMessage, pending } = useSubmit(form, (v) =>
    onSave({
      ...v,
      starts_at: fromLocal(v.starts_at, zone),
      ends_at: fromLocal(v.ends_at, zone),
      speakers: v.speakers.map(Number),
    }),
  );
  const errors = form.formState.errors;
  return (
    <form onSubmit={onSubmit} noValidate className="grid gap-5">
      {errorMessage && <Alert tone="danger">{errorMessage}</Alert>}
      {languagesOf(event).map((l) => (
        <TextField key={l} label={label(t("session_title"), l)} dir={direction(l)} error={errors.title?.[l]} {...form.register(`title.${l}`)} />
      ))}
      <TextField label={labels("starts_at")} type="datetime-local" error={errors.starts_at} {...form.register("starts_at")} />
      <TextField label={labels("ends_at")} type="datetime-local" error={errors.ends_at} {...form.register("ends_at")} />
      <TextField label={t("room")} error={errors.room} {...form.register("room")} />
      {speakers.length > 0 && (
        <fieldset className="grid gap-2">
          <legend className="mb-1 text-sm font-medium">{t("speakers")}</legend>
          {speakers.map((s, i) => (
            <label key={i} className="flex items-center gap-2">
              <input type="checkbox" value={i} className="size-4 accent-door" {...form.register("speakers")} />
              {s.name}
            </label>
          ))}
        </fieldset>
      )}
      {languagesOf(event).map((l) => (
        <TextArea
          key={l}
          label={label(labels("description"), l)}
          dir={direction(l)}
          error={errors.description?.[l]}
          {...form.register(`description.${l}`)}
        />
      ))}
      <Button type="submit" pending={pending}>
        {common("save")}
      </Button>
    </form>
  );
}

function SponsorForm({ event, value, onSave }: FormProps<Sponsor>) {
  const t = useTranslations("program");
  const common = useTranslations("common");
  const form = useForm<Sponsor>({
    resolver: zodResolver(sponsorSchema),
    defaultValues: { name: value?.name ?? "", website: value?.website ?? "", logo: value?.logo ?? null },
  });
  const logo = useWatch({ control: form.control, name: "logo" });
  const { onSubmit, errorMessage, pending } = useSubmit(form, onSave);
  const errors = form.formState.errors;
  return (
    <form onSubmit={onSubmit} noValidate className="grid gap-5">
      {errorMessage && <Alert tone="danger">{errorMessage}</Alert>}
      <TextField label={t("name")} error={errors.name} {...form.register("name")} />
      <TextField label={t("website")} type="url" dir="ltr" error={errors.website} {...form.register("website")} />
      <ImageField
        label={t("logo")}
        uploadTo={`/events/${event.id}/images`}
        value={logo}
        onChange={(image) => form.setValue("logo", image)}
      />
      <Button type="submit" pending={pending}>
        {common("save")}
      </Button>
    </form>
  );
}
