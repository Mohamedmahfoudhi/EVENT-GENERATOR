import type { ReactNode } from "react";
import { EventShell } from "@/features/events/event-shell";

export default function EventLayout({ children }: { children: ReactNode }) {
  return <EventShell>{children}</EventShell>;
}
