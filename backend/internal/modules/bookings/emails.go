package bookings

import (
	"context"
	"fmt"
	"strings"

	"instantevent/internal/modules/events"
	"instantevent/internal/modules/notifications"
	"instantevent/internal/platform/i18n"
)

// Compose writes the email of a notification from the data of today, not of the day it was planned.
// It returns false when the email no longer makes sense.
func (s *Service) Compose(ctx context.Context, n notifications.Notification) (notifications.Email, bool, error) {
	b, err := s.Repo.ByID(ctx, n.BookingID)
	if err != nil {
		return notifications.Email{}, false, err
	}
	e, err := s.Events.ByID(ctx, b.EventID)
	if err != nil {
		return notifications.Email{}, false, err
	}
	_, organizer, err := s.Events.Summary(ctx, e)
	if err != nil {
		return notifications.Email{}, false, err
	}
	active := b.Status == Confirmed && e.Status != events.Cancelled
	if (n.Kind == notifications.BookingConfirmed || n.Kind == notifications.EventReminder) && !active {
		return notifications.Email{}, false, nil
	}
	place := strings.Join(nonEmpty(e.VenueName, e.VenueAddress, e.VenueCity), ", ")
	if e.VenueType == events.Online {
		place = ""
	}
	mail := notifications.Email{
		To: b.Email, Locale: b.Locale, Template: n.Kind,
		Path: fmt.Sprintf("/booking/%s?token=%s&lang=%s", b.Reference, s.Signer.Token(bookingLink, b.ID), b.Locale),
		Data: map[string]string{"name": b.FullName, "event": e.Text(b.Locale).Title, "organizer": organizer.Name, "reference": b.Reference},
		Details: []notifications.Detail{
			{Label: "date", Value: i18n.Period(e.StartsAt, e.EndsAt, e.TimeZone, b.Locale)},
			{Label: "place", Value: place},
			{Label: "reference", Value: b.Reference},
		},
	}
	if !active {
		return mail, true, nil
	}
	if e.VenueType != events.InPerson {
		mail.Details = append(mail.Details, notifications.Detail{Label: "online", Value: e.OnlineURL})
	}
	for _, t := range b.Tickets {
		png, err := qrPNG(s.Signer.Code(TicketPurpose, t.ID))
		if err != nil {
			return mail, false, err
		}
		mail.Pictures = append(mail.Pictures, notifications.Picture{ID: t.ID.String(), PNG: png, Title: t.HolderName,
			Caption: t.Type.Name.Pick(b.Locale, e.DefaultLocale)})
	}
	return mail, true, nil
}

func nonEmpty(values ...string) []string {
	var out []string
	for _, v := range values {
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}
