import { useTranslations } from "next-intl";
import type { Page } from "@/lib/types";
import { Button } from "./button";

export function Pagination({ meta, onPage }: { meta: Page<never>["meta"]; onPage: (page: number) => void }) {
  const t = useTranslations("common");
  const { page } = meta;
  const pages = Math.max(1, Math.ceil(meta.total / meta.per_page));
  if (pages === 1) return null;
  return (
    <nav aria-label={t("pagination")} className="mt-4 flex items-center gap-3 text-sm text-muted">
      <Button variant="secondary" size="sm" disabled={page === 1} onClick={() => onPage(page - 1)}>
        {t("previous")}
      </Button>
      {t("page", { page, pages })}
      <Button variant="secondary" size="sm" disabled={page >= pages} onClick={() => onPage(page + 1)}>
        {t("next")}
      </Button>
    </nav>
  );
}
