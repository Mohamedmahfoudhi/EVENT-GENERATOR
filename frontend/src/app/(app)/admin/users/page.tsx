import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { UserList } from "@/features/admin/users";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations())("admin.users.title") };
}

export default function UserListPage() {
  return <UserList />;
}
