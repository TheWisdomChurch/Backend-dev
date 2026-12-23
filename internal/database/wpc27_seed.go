package database

import (
	"database/sql"
	"fmt"

	"gorm.io/gorm"
)

type wpc27FieldSpec struct {
	Key      string
	Label    string
	Type     string
	Required bool
	Order    int
}

var wpc27DefaultFields = []wpc27FieldSpec{
	{Key: "full_name", Label: "Full Name", Type: "text", Required: true, Order: 1},
	{Key: "email", Label: "Email Address", Type: "email", Required: true, Order: 2},
	{Key: "phone", Label: "Phone / WhatsApp", Type: "tel", Required: true, Order: 3},
	{Key: "attendance_mode", Label: "Attendance Mode", Type: "text", Required: false, Order: 4},
	{Key: "days_attending", Label: "Days Attending", Type: "text", Required: false, Order: 5},
	{Key: "location", Label: "City / Location", Type: "text", Required: false, Order: 6},
	{Key: "prayer_request", Label: "Expectation / Prayer Request", Type: "textarea", Required: false, Order: 7},
	{Key: "pass_code", Label: "WPC '27 Pass Code", Type: "text", Required: false, Order: 8},
	{Key: "utm_source", Label: "UTM Source", Type: "text", Required: false, Order: 9},
	{Key: "utm_medium", Label: "UTM Medium", Type: "text", Required: false, Order: 10},
	{Key: "utm_campaign", Label: "UTM Campaign", Type: "text", Required: false, Order: 11},
}

// EnsureWPC27Form idempotently ensures the published "wpc-2027" registration form
// and its structured fields exist in PostgreSQL so wpc27-web registrations sync
// directly into Admin Portal's WPC '27 Hub and Email Marketing audiences.
func EnsureWPC27Form(gormDB *gorm.DB) error {
	if gormDB == nil {
		return nil
	}
	db, err := gormDB.DB()
	if err != nil {
		return fmt.Errorf("unwrap sql.DB for wpc-2027 seed: %w", err)
	}

	const defaultSettingsJSON = `{
		"responseEmailEnabled": true,
		"responseEmailSubject": "You're Registered for Wisdom Power Conference '27 — The Almighty God!",
		"responseEmailMessage": "Thank you for registering for Wisdom Power Conference '27 (Theme: THE ALMIGHTY GOD), taking place 25–28 March 2027 at The Wisdom Church, Honour Garden, Alasia, Lekki–Epe Expressway, Lagos. Come expectant for four days of Pre-Conference Prayers (Thu 25 Mar), Morning & Evening Power Sessions (Fri 26 & Sat 27 Mar), and our Grand Finale (Sun 28 Mar). Don't forget to create and share your personalized 'I Will Be Attending' DP at https://wpc27.wisdomchurchhq.org/dp!",
		"eventDate": "2027-03-25",
		"eventTime": "5:00 PM WAT",
		"eventLocation": "The Wisdom Church, Honour Garden, Alasia, Lekki–Epe Expressway, Lagos"
	}`

	var formID string
	err = db.QueryRow(`
		SELECT id::text
		FROM public.forms
		WHERE slug = 'wpc-2027' AND deleted_at IS NULL
		LIMIT 1
	`).Scan(&formID)

	if err == sql.ErrNoRows {
		err = db.QueryRow(`
			INSERT INTO public.forms (
				title,
				description,
				slug,
				is_published,
				status,
				published_at,
				settings
			) VALUES (
				'Wisdom Power Conference ''27 — The Almighty God',
				'Official registration for Wisdom Power Conference ''27 (25–28 March 2027) at The Wisdom Church, Honour Garden, Alasia, Lekki–Epe Expressway, Lagos.',
				'wpc-2027',
				true,
				'published',
				CURRENT_TIMESTAMP,
				$1::jsonb
			)
			RETURNING id::text
		`, defaultSettingsJSON).Scan(&formID)
		if err != nil {
			return fmt.Errorf("seed wpc-2027 form: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("lookup wpc-2027 form: %w", err)
	} else {
		_, _ = db.Exec(`
			UPDATE public.forms
			SET settings = $1::jsonb
			WHERE id = $2::uuid AND settings IS NULL
		`, defaultSettingsJSON, formID)
	}

	for _, f := range wpc27DefaultFields {
		var exists bool
		if err := db.QueryRow(`
			SELECT EXISTS (
				SELECT 1 FROM public.form_fields
				WHERE form_id = $1::uuid AND key = $2 AND deleted_at IS NULL
			)
		`, formID, f.Key).Scan(&exists); err != nil {
			return fmt.Errorf("check wpc-2027 field %s: %w", f.Key, err)
		}
		if exists {
			continue
		}
		if _, err := db.Exec(`
			INSERT INTO public.form_fields (form_id, key, label, type, required, "order")
			VALUES ($1::uuid, $2, $3, $4, $5, $6)
		`, formID, f.Key, f.Label, f.Type, f.Required, f.Order); err != nil {
			return fmt.Errorf("insert wpc-2027 field %s: %w", f.Key, err)
		}
	}

	return nil
}
