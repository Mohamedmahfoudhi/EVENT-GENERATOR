package bookings

import (
	"context"
	"io"
	"time"

	"instantevent/internal/modules/events"
	"instantevent/internal/platform/xlsx"
)

var exportTexts = map[string]struct {
	columns []string
	values  map[string]string
}{
	"en": {[]string{"Reference", "Status", "Participant", "Ticket", "Category", "Contact", "Email", "Phone", "Registered on", "Checked in on"},
		map[string]string{Confirmed: "Confirmed", Cancelled: "Cancelled", "standard": "Standard", "vip": "VIP", "early_bird": "Early bird", "invitation": "Invitation"}},
	"fr": {[]string{"Référence", "Statut", "Participant", "Billet", "Catégorie", "Contact", "E-mail", "Téléphone", "Inscrit le", "Arrivé le"},
		map[string]string{Confirmed: "Confirmée", Cancelled: "Annulée", "standard": "Standard", "vip": "VIP", "early_bird": "Tarif anticipé", "invitation": "Invitation"}},
	"ar": {[]string{"المرجع", "الحالة", "المشارك", "التذكرة", "الفئة", "جهة الاتصال", "البريد الإلكتروني", "الهاتف", "تاريخ التسجيل", "تاريخ الحضور"},
		map[string]string{Confirmed: "مؤكد", Cancelled: "ملغى", "standard": "عادية", "vip": "كبار الضيوف", "early_bird": "حجز مبكر", "invitation": "دعوة"}},
}

// Export writes one row per ticket, for the same filters as the list. It reads in pages, so the size of the
// event does not matter.
func (s *Service) Export(ctx context.Context, w io.Writer, e events.Event, f Filter, locale string) error {
	texts := exportTexts[locale]
	zone, err := time.LoadLocation(e.TimeZone)
	if err != nil {
		return err
	}
	day := func(t time.Time) string { return t.In(zone).Format("2006-01-02 15:04") }
	sheet, err := xlsx.New(w, locale == "ar", len(texts.columns))
	if err != nil {
		return err
	}
	if err := sheet.Row(texts.columns...); err != nil {
		return err
	}
	f.EventID = e.ID
	for {
		list, err := s.Repo.batch(ctx, f, 500)
		if err != nil {
			return err
		}
		if len(list) == 0 {
			return sheet.Close()
		}
		for _, b := range list {
			for _, t := range b.Tickets {
				arrived := ""
				if t.CheckIn != nil {
					arrived = day(t.CheckIn.CreatedAt)
				}
				if err := sheet.Row(b.Reference, texts.values[b.Status], t.HolderName, t.Type.Name.Pick(locale, e.DefaultLocale),
					texts.values[t.Type.Category], b.FullName, b.Email, b.Phone, day(b.CreatedAt), arrived); err != nil {
					return err
				}
			}
		}
		f.after = &list[len(list)-1]
	}
}
