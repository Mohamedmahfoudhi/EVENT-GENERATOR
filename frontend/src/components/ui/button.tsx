import { cva, type VariantProps } from "class-variance-authority";
import { LoaderCircle } from "lucide-react";
import { Slot } from "radix-ui";
import type { ComponentProps } from "react";
import { cn } from "@/lib/cn";

const button = cva(
  "inline-flex shrink-0 items-center justify-center gap-2 rounded-md font-medium whitespace-nowrap transition-colors disabled:opacity-60",
  {
    variants: {
      variant: {
        primary: "bg-door text-white hover:bg-door-deep",
        secondary: "border border-line bg-white text-ink hover:border-door hover:text-door",
        ghost: "text-muted hover:bg-wall hover:text-ink",
        danger: "bg-danger text-white hover:bg-danger/90",
      },
      size: { md: "h-11 px-5 text-base", sm: "h-9 px-3 text-sm" },
    },
    defaultVariants: { variant: "primary", size: "md" },
  },
);

type Props = ComponentProps<"button"> & VariantProps<typeof button> & { asChild?: boolean; pending?: boolean };

export function Button({ variant, size, asChild, pending, className, children, type = "button", ...props }: Props) {
  if (asChild) {
    return (
      <Slot.Root className={cn(button({ variant, size }), className)} {...props}>
        {children}
      </Slot.Root>
    );
  }
  return (
    <button
      type={type}
      aria-busy={pending || undefined}
      className={cn(button({ variant, size }), className)}
      {...props}
      disabled={pending || props.disabled}
    >
      {pending && <LoaderCircle aria-hidden className="size-4 animate-spin" />}
      {children}
    </button>
  );
}
