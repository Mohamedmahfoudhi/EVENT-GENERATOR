"use client";

import { useTranslations } from "next-intl";
import { Button } from "./button";
import { Dialog } from "./dialog";

type Props = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: string;
  description: string;
  action: string;
  pending: boolean;
  onConfirm: () => void;
};

export function ConfirmDialog({ action, pending, onConfirm, ...dialog }: Props) {
  const t = useTranslations("common");
  return (
    <Dialog {...dialog}>
      <div className="flex flex-wrap justify-end gap-3">
        <Button variant="secondary" onClick={() => dialog.onOpenChange(false)}>
          {t("cancel")}
        </Button>
        <Button variant="danger" pending={pending} onClick={onConfirm}>
          {action}
        </Button>
      </div>
    </Dialog>
  );
}
