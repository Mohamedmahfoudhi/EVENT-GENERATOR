export function Skeleton({ className = "h-5" }: { className?: string }) {
  return <div aria-hidden className={`animate-pulse rounded bg-line/60 ${className}`} />;
}
