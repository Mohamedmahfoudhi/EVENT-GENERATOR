import Link from "next/link";
import { useTranslations } from "next-intl";

export function Logo({ href = "/" }: { href?: string }) {
  const t = useTranslations("common");
  return (
    <Link href={href} aria-label={t("home")} className="inline-flex items-center gap-2.5 text-ink">
      <svg viewBox="0 0 24 28" className="h-7" aria-hidden="true">
        <path d="M0 28V12a12 12 0 0 1 24 0v16z" className="fill-door" />
        <path d="M12 3v25" className="stroke-white" strokeWidth="1.5" />
        <circle cx="8.6" cy="17" r="1.6" className="fill-glaze" />
        <circle cx="15.4" cy="17" r="1.6" className="fill-glaze" />
      </svg>
      <span dir="ltr" className="font-display text-xl font-semibold">
        Instant Event
      </span>
    </Link>
  );
}
