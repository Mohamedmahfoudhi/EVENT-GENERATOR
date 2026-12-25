import { cn } from "@/lib/cn";

/** The logo, or the initial of the organization. The name is always displayed next to it. */
export function OrganizationMark({ name, logoUrl, className }: { name: string; logoUrl: string; className?: string }) {
  const box = "size-9 shrink-0 rounded";
  if (logoUrl) {
    // The API already serves a small, cached PNG, so the image optimizer would add nothing.
    // eslint-disable-next-line @next/next/no-img-element
    return <img src={logoUrl} alt="" className={cn(box, "bg-white object-contain", className)} />;
  }
  return (
    <span aria-hidden className={cn(box, "grid place-items-center bg-door font-display text-lg text-white", className)}>
      {Array.from(name)[0]?.toUpperCase()}
    </span>
  );
}
