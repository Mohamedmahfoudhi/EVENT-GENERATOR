"use client";

import {
  Building2, CalendarDays, Check, ChevronsUpDown, Layers, LayoutDashboard, LayoutTemplate, LogOut, Settings2, ShieldCheck, Menu as MenuIcon, Plus, UserRound, Users, X,
} from "lucide-react";
import Link from "next/link";
import { useParams, usePathname, useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useState, type ReactNode } from "react";
import { toast } from "sonner";
import { Logo } from "@/components/brand/logo";
import { Alert } from "@/components/ui/alert";
import { Menu, MenuContent, MenuItem, MenuSeparator, MenuTrigger } from "@/components/ui/menu";
import { OrganizationMark } from "@/features/organizations/organization-mark";
import { request } from "@/lib/api";
import { cn } from "@/lib/cn";
import { useErrorMessage } from "@/lib/form";
import { can, useSession } from "./session";

export function AppShell({ announcement, children }: { announcement?: string; children: ReactNode }) {
  const t = useTranslations();
  const pathname = usePathname();
  const { orgId } = useParams<{ orgId?: string }>();
  const { organizations } = useSession();
  // The drawer closes by itself on navigation, because it is only open for the path it was opened on.
  const [openOn, setOpenOn] = useState<string | null>(null);
  const open = openOn === pathname;

  // Pages without an organization, such as the account, keep a way back to the first one.
  const current = organizations.find((o) => o.organization_id === orgId) ?? organizations[0];
  const base = current && `/organizations/${current.organization_id}`;
  const administration = pathname.startsWith("/admin");
  const links = administration
    ? [
        { href: "/admin", label: t("nav.overview"), icon: LayoutDashboard },
        { href: "/admin/organizations", label: t("admin.organizations.title"), icon: Building2 },
        { href: "/admin/users", label: t("admin.users.title"), icon: Users },
        { href: "/admin/plans", label: t("admin.plans.title"), icon: Layers },
        { href: "/admin/templates", label: t("admin.templates.title"), icon: LayoutTemplate },
        { href: "/admin/settings", label: t("admin.settings.title"), icon: Settings2 },
      ]
    : current
    ? [
        { href: base, label: t("nav.overview"), icon: LayoutDashboard, show: true },
        { href: `${base}/events`, label: t("nav.events"), icon: CalendarDays, show: can(current, "events.view") },
        { href: `${base}/members`, label: t("nav.team"), icon: Users, show: can(current, "members.view") },
        { href: `${base}/subscription`, label: t("nav.subscription"), icon: Layers, show: can(current, "subscription.view") },
        { href: `${base}/settings`, label: t("nav.settings"), icon: Building2, show: true },
      ].filter((l) => l.show)
    : [];

  return (
    <div className="min-h-dvh lg:grid lg:grid-cols-[17rem_1fr]">
      <div className="flex items-center justify-between border-b border-line bg-wall px-4 py-3 lg:hidden">
        <Logo href="/dashboard" />
        <button
          type="button"
          aria-expanded={open}
          aria-controls="sidebar"
          aria-label={open ? t("common.close") : t("common.menu")}
          onClick={() => setOpenOn(open ? null : pathname)}
          className="rounded-md p-2"
        >
          {open ? <X aria-hidden /> : <MenuIcon aria-hidden />}
        </button>
      </div>
      <aside
        id="sidebar"
        className={cn(
          "flex-col gap-6 border-line bg-wall p-4 lg:sticky lg:top-0 lg:flex lg:h-dvh lg:border-e",
          open ? "flex border-b" : "hidden",
        )}
      >
        <div className="hidden px-2 pt-2 lg:block">
          <Logo href="/dashboard" />
        </div>
        {current && !administration && <OrganizationSwitcher currentId={current.organization_id} />}
        <nav aria-label={t("nav.main")} className="grid gap-1">
          {links.map(({ href, label, icon: Icon }) => {
            const active = pathname === href || (href !== base && href !== "/admin" && pathname.startsWith(`${href}/`));
            return (
              <Link
                key={href}
                href={href}
                aria-current={active ? "page" : undefined}
                className={cn(
                  "flex h-11 items-center gap-3 rounded-md px-3 transition-colors",
                  active ? "bg-door text-white" : "hover:bg-white",
                )}
              >
                <Icon aria-hidden className="size-5" />
                {label}
              </Link>
            );
          })}
        </nav>
        <UserMenu />
      </aside>
      <main className="mx-auto w-full max-w-5xl px-4 py-8 has-data-wide:max-w-none sm:px-8 lg:py-12">
        {announcement && (
          <div className="mb-8">
            <Alert tone="warning">
              <span dir="auto">{announcement}</span>
            </Alert>
          </div>
        )}
        {children}
      </main>
    </div>
  );
}

function OrganizationSwitcher({ currentId }: { currentId: string }) {
  const t = useTranslations("nav");
  const { organizations } = useSession();
  const current = organizations.find((o) => o.organization_id === currentId)!;
  return (
    <Menu>
      <MenuTrigger
        aria-label={`${t("switch")}: ${current.name}`}
        className="flex items-center gap-3 rounded-md border border-line bg-white p-2.5 text-start hover:border-door"
      >
        <OrganizationMark name={current.name} logoUrl={current.logo_url} />
        <span className="min-w-0 flex-1 truncate font-medium">{current.name}</span>
        <ChevronsUpDown aria-hidden className="size-4 shrink-0 text-muted" />
      </MenuTrigger>
      <MenuContent align="start" className="w-(--radix-dropdown-menu-trigger-width)">
        {organizations.map((o) => (
          <MenuItem key={o.organization_id} asChild>
            <Link href={`/organizations/${o.organization_id}`}>
              <span className="min-w-0 flex-1 truncate">{o.name}</span>
              {o.organization_id === currentId && <Check aria-hidden className="size-4" />}
            </Link>
          </MenuItem>
        ))}
        <MenuSeparator />
        <MenuItem asChild>
          <Link href="/organizations/new">
            <Plus aria-hidden className="size-4" />
            {t("new_organization")}
          </Link>
        </MenuItem>
      </MenuContent>
    </Menu>
  );
}

function UserMenu() {
  const t = useTranslations("nav");
  const { user } = useSession();
  const router = useRouter();
  const message = useErrorMessage();
  async function logout() {
    try {
      await request("/auth/logout", { method: "POST" });
      router.replace("/login");
      router.refresh();
    } catch (error) {
      toast.error(message(error));
    }
  }
  return (
    <Menu>
      <MenuTrigger className="mt-auto flex items-center gap-3 rounded-md p-2.5 text-start hover:bg-white">
        <UserRound aria-hidden className="size-5 shrink-0 text-muted" />
        <span className="min-w-0 flex-1">
          <span className="block truncate font-medium">{user.full_name}</span>
          <span className="block truncate text-sm text-muted">{user.email}</span>
        </span>
      </MenuTrigger>
      <MenuContent align="start" side="top">
        <MenuItem asChild>
          <Link href="/account">
            <UserRound aria-hidden className="size-4" />
            {t("account")}
          </Link>
        </MenuItem>
        {user.is_super_admin && (
          <MenuItem asChild>
            <Link href="/admin">
              <ShieldCheck aria-hidden className="size-4" />
              {t("administration")}
            </Link>
          </MenuItem>
        )}
        <MenuItem onSelect={logout}>
          <LogOut aria-hidden className="size-4 rtl:-scale-x-100" />
          {t("logout")}
        </MenuItem>
      </MenuContent>
    </Menu>
  );
}
