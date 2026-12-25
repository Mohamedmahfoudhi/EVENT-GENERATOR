"use client";

import { createContext, useContext, type ReactNode } from "react";
import type { Me, Membership, Permission } from "@/lib/types";

const SessionContext = createContext<Me | null>(null);

/** The session is loaded by the server layout. Call router.refresh() after changing it. */
export function SessionProvider({ me, children }: { me: Me; children: ReactNode }) {
  return <SessionContext.Provider value={me}>{children}</SessionContext.Provider>;
}

export function useSession(): Me {
  const me = useContext(SessionContext);
  if (!me) throw new Error("useSession must be used inside SessionProvider");
  return me;
}

/** Permissions only hide what the API would refuse. They are not a protection. */
export function can(membership: Membership, permission: Permission) {
  const writes = !permission.endsWith(".view");
  return membership.permissions.includes(permission) && !(writes && membership.status === "suspended");
}
