import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { BookingView } from "@/features/bookings/booking-view";
import { serverGet } from "@/lib/server-api";
import type { OwnBooking } from "@/lib/types";

/** The address holds the key of the booking, so it must not leak to search engines or other sites. */
export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations("ticket"))("page_title"), robots: { index: false }, referrer: "no-referrer" };
}

export default async function BookingPage({ params, searchParams }: PageProps<"/booking/[reference]">) {
  const [{ reference }, { token }] = await Promise.all([params, searchParams]);
  if (typeof token !== "string" || !/^[\w-]{1,64}$/.test(token)) notFound();
  const booking = await serverGet<{ data: OwnBooking }>(`/public/bookings/${encodeURIComponent(reference)}`, { "Booking-Token": token });
  if (!booking) notFound();
  return <BookingView initial={booking.data} token={token} />;
}
