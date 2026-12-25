"use client";

import { useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { requestData } from "@/lib/api";
import { cn } from "@/lib/cn";
import { useErrorMessage } from "@/lib/form";
import type { Image } from "@/lib/types";
import { Button } from "./button";

type Props = {
  label: string;
  hint?: string;
  value: Image | null;
  onChange: (image: Image | null) => void;
  /** API path that receives the file. */
  uploadTo: string;
  className?: string;
};

/** Uploads an image at once and gives back its reference. The form decides when to use it. */
export function ImageField({ label, hint, value, onChange, uploadTo, className }: Props) {
  const t = useTranslations("image");
  const message = useErrorMessage();
  const input = useRef<HTMLInputElement>(null);
  const id = useId();
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function upload(file: File) {
    setPending(true);
    setError(null);
    try {
      const body = new FormData();
      body.append("file", file);
      onChange(await requestData<Image>(uploadTo, { method: "POST", body }));
    } catch (e) {
      setError(message(e));
    } finally {
      setPending(false);
    }
  }

  return (
    <div role="group" aria-labelledby={id} className="grid gap-1.5">
      <span id={id} className="text-sm font-medium">
        {label}
      </span>
      <div className="flex flex-wrap items-center gap-4">
        {value && (
          // eslint-disable-next-line @next/next/no-img-element
          <img src={value.url} alt="" className={cn("h-24 max-w-48 rounded border border-line bg-white object-contain", className)} />
        )}
        <input
          ref={input}
          type="file"
          accept="image/png,image/jpeg,image/webp"
          aria-label={label}
          className="hidden"
          onChange={(e) => {
            const file = e.target.files?.[0];
            e.target.value = ""; // lets the same file be chosen again after an error
            if (file) upload(file);
          }}
        />
        <Button variant="secondary" size="sm" pending={pending} onClick={() => input.current?.click()}>
          {value ? t("replace") : t("choose")}
        </Button>
        {value && (
          <Button variant="ghost" size="sm" disabled={pending} onClick={() => onChange(null)}>
            {t("remove")}
          </Button>
        )}
      </div>
      {error ? (
        <p role="alert" className="text-sm text-danger">
          {error}
        </p>
      ) : (
        <p className="text-sm text-muted">{hint ?? t("hint")}</p>
      )}
    </div>
  );
}
