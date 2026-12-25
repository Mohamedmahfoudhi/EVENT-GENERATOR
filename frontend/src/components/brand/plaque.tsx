/** A ceramic street plaque carrying the address of an event. */
export function Plaque({ slug, label, host = "instantevent.tn" }: { slug: string; label: string; host?: string }) {
  return (
    <figure
      aria-label={label}
      dir="ltr"
      className="rounded-[3px] bg-white p-1.5 text-center shadow-[0_2px_0_var(--color-line)] ring-1 ring-line"
    >
      <div className="rounded-[2px] border-[3px] border-door px-4 py-3 leading-snug text-door">
        <span className="block text-sm">{host}/e/</span>
        <span className="block font-display text-lg font-semibold break-words">{slug}</span>
      </div>
    </figure>
  );
}
