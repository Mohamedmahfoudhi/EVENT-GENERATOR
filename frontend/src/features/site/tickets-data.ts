import type { SiteData } from "@/lib/types";

/** Tickets are shown while people can still register, and to the team before publication. */
export const hasTickets = (data: SiteData) => data.tickets.length > 0 && (data.status === "published" || data.status === "draft");
