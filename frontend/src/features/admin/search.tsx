import { Search as Icon } from "lucide-react";
import { control } from "@/components/ui/field";
import { cn } from "@/lib/cn";

export function Search({ label, value, onChange }: { label: string; value: string; onChange: (value: string) => void }) {
  return (
    <div className="relative mb-4 max-w-md">
      <Icon aria-hidden className="absolute start-3 top-3 size-5 text-muted" />
      <input
        type="search"
        aria-label={label}
        placeholder={label}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        className={cn(control, "h-11 ps-10")}
      />
    </div>
  );
}
