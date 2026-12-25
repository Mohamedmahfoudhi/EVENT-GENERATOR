import { notFound } from "next/navigation";
import type { ReactNode } from "react";
import { getSession } from "@/lib/session";

/** Pages of the Super Admins. The API checks the same right on every request. */
export default async function AdminLayout({ children }: { children: ReactNode }) {
  const me = await getSession();
  if (!me?.user.is_super_admin) notFound();
  return children;
}
