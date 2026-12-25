export type Role = "organization_admin" | "event_manager" | "event_staff";
export const roles: Role[] = ["organization_admin", "event_manager", "event_staff"];

export type Permission =
  | "organization.view"
  | "organization.update"
  | "members.view"
  | "members.manage";

export const organizationTypes = [
  "company",
  "public_administration",
  "association",
  "training_center",
  "event_organizer",
] as const;
export type OrganizationType = (typeof organizationTypes)[number];

export type User = {
  id: string;
  email: string;
  full_name: string;
  locale: "en" | "fr" | "ar";
  is_super_admin: boolean;
};

export type Membership = {
  organization_id: string;
  name: string;
  logo_url: string;
  status: "active" | "suspended";
  role: Role;
  permissions: Permission[];
};

export type Me = { user: User; organizations: Membership[] };

export type Organization = {
  id: string;
  name: string;
  type: OrganizationType;
  description: string;
  email: string;
  phone: string;
  website: string;
  address_line: string;
  city: string;
  postal_code: string;
  country: string;
  logo_url: string;
  status: "active" | "suspended";
  created_at: string;
};

export type Member = {
  id: string;
  user_id: string;
  full_name: string;
  email: string;
  role: Role;
  joined_at: string;
};

export type Invitation = {
  id: string;
  email: string;
  role: Role;
  created_at: string;
  expires_at: string;
  expired: boolean;
};

export type InvitationPreview = {
  organization_name: string;
  email: string;
  role: Role;
  expires_at: string;
};

export type Page<T> = { data: T[]; meta: { page: number; per_page: number; total: number } };
