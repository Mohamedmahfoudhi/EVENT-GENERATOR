import type { ReactNode } from "react";

/** A titled block of a settings page: explanation on one side, controls on the other. */
export function Section({ title, description, children }: { title: string; description?: string; children: ReactNode }) {
  return (
    <section className="grid gap-x-12 gap-y-5 border-t border-line py-8 first:border-t-0 first:pt-0 lg:grid-cols-[15rem_minmax(0,34rem)]">
      <div>
        <h2 className="text-lg">{title}</h2>
        {description && <p className="mt-1 text-sm text-muted">{description}</p>}
      </div>
      <div className="grid content-start gap-5">{children}</div>
    </section>
  );
}

export function PageHeader({ title, description, action }: { title: string; description?: string; action?: ReactNode }) {
  return (
    <header className="flex flex-wrap items-end justify-between gap-4 pb-8">
      <div>
        <h1 className="text-3xl">{title}</h1>
        {description && <p className="mt-2 max-w-[60ch] text-muted">{description}</p>}
      </div>
      {action}
    </header>
  );
}
