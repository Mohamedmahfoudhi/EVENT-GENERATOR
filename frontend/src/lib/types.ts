import type { Locale } from "@/i18n/config";

export type Role = "organization_admin" | "event_manager" | "event_staff";
export const roles: Role[] = ["organization_admin", "event_manager", "event_staff"];

export type Permission =
  | "organization.view"
  | "organization.update"
  | "members.view"
  | "members.manage"
  | "events.view"
  | "events.all"
  | "events.create"
  | "events.update"
  | "events.publish"
  | "events.slug"
  | "events.delete"
  | "events.assign"
  | "tickets.manage"
  | "bookings.view"
  | "bookings.manage"
  | "checkin.scan"
  | "checkin.undo"
  | "reports.view"
  | "subscription.view"
  | "subscription.manage";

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
  locale: Locale;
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

/** A text in several languages. */
export type Text = Partial<Record<Locale, string>>;

export type Image = { id: string; url: string };

export const eventStatuses = ["draft", "published", "closed", "completed", "cancelled"] as const;
export type EventStatus = (typeof eventStatuses)[number];

export const categories = [
  "conference",
  "seminar",
  "training",
  "workshop",
  "networking",
  "corporate",
  "public",
  "forum",
] as const;
export type Category = (typeof categories)[number];

export const visibilities = ["public", "unlisted", "private"] as const;
export type Visibility = (typeof visibilities)[number];

export const venueTypes = ["in_person", "online", "hybrid"] as const;
export type VenueType = (typeof venueTypes)[number];

export type EventText = {
  title: string;
  summary: string;
  description: string;
  seo_title: string;
  seo_description: string;
};

export type Event = {
  id: string;
  organization_id: string;
  slug: string;
  public_url: string;
  status: EventStatus;
  visibility: Visibility;
  category: Category;
  default_locale: Locale;
  translations: Partial<Record<Locale, EventText>>;
  venue_type: VenueType;
  venue_name: string;
  venue_address: string;
  venue_city: string;
  online_url: string;
  starts_at: string;
  ends_at: string;
  time_zone: string;
  capacity: number | null;
  seats_reserved: number;
  cover: Image | null;
  published_at: string | null;
  created_at: string;
  missing: { field: string; code: string }[];
};

export type Speaker = { name: string; headline: Text; bio: Text; photo: Image | null };
export type Session = {
  starts_at: string;
  ends_at: string;
  title: Text;
  description: Text;
  room: string;
  speakers: number[];
};
export type Sponsor = { name: string; website: string; logo: Image | null };
export type Program = { speakers: Speaker[]; sessions: Session[]; sponsors: Sponsor[] };

export type Assignee = { member_id: string; full_name: string; email: string; role: Role };

export type PublicSummary = Pick<
  Event,
  | "slug"
  | "status"
  | "category"
  | "default_locale"
  | "translations"
  | "venue_type"
  | "venue_name"
  | "venue_address"
  | "venue_city"
  | "starts_at"
  | "ends_at"
  | "time_zone"
  | "cover"
>;

export type Organizer = { name: string; description: string; email: string; phone: string; website: string; logo_url: string };

/** Everything the public website of an event shows. */
export type PublicEvent = PublicSummary & { indexable: boolean; organizer: Organizer; program: Program };

export const sectionTypes = [
  "header",
  "hero",
  "description",
  "agenda",
  "speakers",
  "tickets",
  "venue",
  "sponsors",
  "contact",
  "footer",
] as const;
export type SectionType = (typeof sectionTypes)[number];

export type PageSection = {
  type: SectionType;
  visible: boolean;
  variant: string;
  title: Text;
  text: Text;
  image_id: string | null;
};

export type PageTheme = {
  primary: string;
  accent: string;
  background: string;
  text: string;
  font: "kufi" | "readex" | "amiri" | "cairo";
  radius: "none" | "small" | "large";
};

/** The design of an event page. It is data only: the renderer decides how to draw it. */
export type PageConfig = { theme: PageTheme; layout: "stacked" | "columns"; sections: PageSection[] };

/** Everything a public page needs: the event and its design. */
export type SiteData = PublicEvent & { page: PageConfig; images: Record<string, Image>; tickets: TicketOffer[]; credit: boolean };

export const ticketCategories = ["standard", "vip", "early_bird", "invitation"] as const;
export type TicketCategory = (typeof ticketCategories)[number];
export type TicketStatus = "available" | "upcoming" | "ended" | "sold_out" | "inactive";

type TicketFacts = {
  id: string;
  category: TicketCategory;
  name: Text;
  description: Text;
  price_millimes: number;
  sales_start_at: string | null;
  sales_end_at: string | null;
  status: TicketStatus;
};

/** A ticket on the event page. `max` is how many can be booked at once now. */
export type TicketOffer = TicketFacts & { max: number };

export type TicketType = TicketFacts & {
  quantity: number;
  reserved: number;
  max_per_booking: number;
  active: boolean;
  invitation_url?: string;
};

export type Ticket = {
  id: string;
  holder_name: string;
  type_id: string;
  type_name: Text;
  category: TicketCategory;
  status: "valid" | "cancelled";
  checked_in_at: string | null;
};

export type ScannedTicket = Omit<Ticket, "type_id"> & { reference: string };
export type ScanResult = "accepted" | "already" | "cancelled" | "wrong_event" | "unknown";
export type Scan = { result: ScanResult; ticket: ScannedTicket | null };

export type Day = { day: string; tickets: number };

export type EventStats = {
  bookings: number;
  cancelled_bookings: number;
  tickets: number;
  checked_in: number;
  capacity: number | null;
  types: { id: string; name: Text; quantity: number; tickets: number; checked_in: number }[];
  daily: Day[];
  arrivals: { hour: string; arrivals: number }[];
};

export type EventLine = {
  id: string;
  title: Text;
  default_locale: Locale;
  status: EventStatus;
  starts_at: string;
  time_zone: string;
  tickets: number;
  checked_in: number;
};

export type OrganizationStats = {
  events: number;
  upcoming: number;
  tickets: number;
  past_tickets: number;
  past_checked_in: number;
  daily: Day[];
  next: EventLine[];
  past: EventLine[];
};

export type BookingStatus = "confirmed" | "cancelled";

/** A registration as the organizer sees it. */
export type Booking = {
  id: string;
  reference: string;
  status: BookingStatus;
  full_name: string;
  email: string;
  phone: string;
  tickets: Ticket[];
  cancelled_at: string | null;
  cancelled_by: "participant" | "organizer" | null;
  created_at: string;
};

/** A registration as the person who booked sees it. */
export type OwnBooking = {
  reference: string;
  status: BookingStatus;
  full_name: string;
  email: string;
  event: PublicSummary;
  organizer: Organizer;
  online_url: string;
  tickets: (Ticket & { qr: string })[];
  can_cancel: boolean;
};

export type EventPage = { template_id: string | null; config: PageConfig; updated_at: string };

export type Template = {
  id: string;
  key: string;
  category: Category;
  name: Text;
  description: Text;
  config: PageConfig;
  position: number;
  active: boolean;
};

/** Limits are null when there is none. */
export type PlanLimits = {
  max_published_events: number | null;
  max_members: number | null;
  max_registrations: number | null;
  max_storage_mb: number | null;
  custom_branding: boolean;
  analytics: boolean;
};

export type Plan = PlanLimits & {
  id: string;
  name: Text;
  description: Text;
  /** Per month. Null when the price is on request. */
  price_millimes: number | null;
  position: number;
  active: boolean;
  is_default: boolean;
};

export type Subscription = {
  plan: Plan;
  since: string | null;
  ends_at: string | null;
  usage: { published_events: number; members: number; registrations: number; storage_bytes: number };
  request: { id: string; plan_id: string; message: string; created_at: string } | null;
  offered: Plan[];
};

export type PlanRequest = {
  id: string;
  organization_id: string;
  organization_name: string;
  plan_id: string;
  plan_name: Text;
  message: string;
  requested_by: string;
  email: string;
  created_at: string;
};

export type OrganizationLine = {
  id: string;
  name: string;
  type: OrganizationType;
  status: "active" | "suspended";
  created_at: string;
  plan_name: Text;
  plan_ends_at: string | null;
  members: number;
  events: number;
};

export type OrganizationDetail = Organization & {
  admins: { full_name: string; email: string }[];
  subscription: Subscription;
  history: { id: string; plan_name: Text; started_at: string; ends_at: string | null; ended_at: string | null; note: string; activated_by: string }[];
};

export type Account = User & { status: "active" | "disabled"; last_login_at: string | null; created_at: string };

export type PlatformStats = {
  organizations: number;
  new_organizations: number;
  users: number;
  new_users: number;
  upcoming: number;
  tickets: number;
  pending_requests: number;
  daily: Day[];
  plans: { id: string; name: Text; organizations: number }[];
};

export type Settings = { support_email: string; registrations_open: boolean; announcement: Text };
