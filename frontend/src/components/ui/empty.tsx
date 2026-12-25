import type { ReactNode } from "react";

/** An empty list says what will appear here and how to start. */
export function Empty({ title, body, children }: { title: string; body?: string; children?: ReactNode }) {
  return (
    <div className="grid justify-items-start gap-2 rounded-md bg-wall px-6 py-10">
      <h2 className="text-lg">{title}</h2>
      {body && <p className="max-w-[55ch] text-muted">{body}</p>}
      {children && <div className="mt-3">{children}</div>}
    </div>
  );
}
