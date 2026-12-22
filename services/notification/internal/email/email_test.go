package email_test

import (
	"context"
	"crypto/tls"
	"errors"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/estmaxime/parkly/services/notification/internal/email"
)

const (
	recipient = "anna@parkly.test"
	appURL    = "https://app.parkly.test"

	// gmailClipBytes is the size from which Gmail cuts an email off.
	gmailClipBytes = 102 * 1024
)

type emailCase struct {
	name     string
	template string
	data     any
	subject  string
	// want is in both the plain text and the HTML.
	want []string
	// notWant is in neither.
	notWant []string
}

func testBooking() email.Booking {
	cet := time.FixedZone("CET", 60*60)

	return email.Booking{
		ID:             "7f0c1f5e-6f0b-4a55-9c0e-0d8f1b2a3c4d",
		ParkingID:      "1b9d6bcd-bbfd-4b2d-9b5d-ab8dfbbd4bed",
		ParkingTitle:   "Garage by the river",
		ParkingAddress: "12 Main Street",
		StartTime:      time.Date(2026, time.December, 24, 14, 0, 0, 0, cet),
		EndTime:        time.Date(2026, time.December, 24, 18, 30, 0, 0, cet),
		Total:          email.Money{AmountCents: 1205, Currency: "EUR"},
	}
}

func emailCases() []emailCase {
	booking := testBooking()
	cancelBefore := booking.StartTime.Add(-2 * time.Hour)
	refund := &booking.Total
	details := []string{
		"Hi Anna,", "Garage by the river", "12 Main Street",
		"Thu, 24 Dec 2026, 14:00 CET", "Thu, 24 Dec 2026, 18:30 CET", "12.05 EUR",
	}
	with := func(more ...string) []string { return append(append([]string{}, details...), more...) }

	return []emailCase{
		{
			name: "welcome driver", template: email.TemplateUserWelcome, data: email.UserWelcome{FirstName: "Anna"},
			subject: "Welcome to Parkly", want: []string{"Hi Anna,", "To book your first spot", appURL + "/explore"},
			notWant: []string{"List your spot"},
		},
		{
			name: "welcome owner", template: email.TemplateUserWelcome, data: email.UserWelcome{FirstName: "Anna", Owner: true},
			subject: "Welcome to Parkly", want: []string{"To get your first booking", appURL + "/parking/create-listing"},
			notWant: []string{"To book your first spot"},
		},
		{
			name: "verification", template: email.TemplateEmailVerification,
			data:    email.EmailVerification{Code: "482913", ExpiresInMinutes: 15},
			subject: "Confirm your email address", want: []string{"482913", "15 minutes"},
		},
		{
			name: "password reset", template: email.TemplatePassReset,
			data:    email.PassReset{FirstName: "Anna", Code: "482913", ExpiresInMinutes: 15},
			subject: "Reset your Parkly password", want: []string{"Hi Anna,", "482913", "15 minutes"},
		},
		{
			name: "password changed", template: email.TemplatePassChanged,
			data:    email.PassChanged{FirstName: "Anna", ChangedAt: booking.StartTime},
			subject: "Your Parkly password was changed", want: []string{"Hi Anna,", "Thu, 24 Dec 2026, 14:00 CET"},
		},
		{
			name: "account deleted", template: email.TemplateUserDeleted, data: email.UserDeleted{FirstName: "Anna"},
			subject: "Your Parkly account was deleted", want: []string{"as you asked"}, notWant: []string{"administrator"},
		},
		{
			name: "account deleted by an admin", template: email.TemplateUserDeleted,
			data:    email.UserDeleted{FirstName: "Anna", ByAdmin: true},
			subject: "Your Parkly account was deleted", want: []string{"administrator"}, notWant: []string{"as you asked"},
		},
		{
			name: "booking requested", template: email.TemplateBookingRequested,
			data:    email.BookingRequested{FirstName: "Anna", Booking: booking, CancelBefore: cancelBefore},
			subject: "Booking waiting for approval: Garage by the river",
			want:    with("Thu, 24 Dec 2026, 12:00 CET", appURL+"/booking/"+booking.ID),
		},
		{
			name: "booking approved", template: email.TemplateBookingApproved,
			data:    email.BookingApproved{FirstName: "Anna", Booking: booking, CancelBefore: cancelBefore},
			subject: "Booking confirmed: Garage by the river, 24 Dec",
			want:    with("Thu, 24 Dec 2026, 12:00 CET", appURL+"/booking/"+booking.ID),
		},
		{
			name: "booking rejected by the owner", template: email.TemplateBookingRejected,
			data:    email.BookingRejected{FirstName: "Anna", Booking: booking, Refund: refund},
			subject: "Booking not approved: Garage by the river",
			want:    with("The owner rejected your booking.", "refunded"), notWant: []string{"another booking"},
		},
		{
			name: "booking rejected without a refund", template: email.TemplateBookingRejected,
			data:    email.BookingRejected{FirstName: "Anna", Booking: booking, SlotTaken: true},
			subject: "Booking not approved: Garage by the river",
			want:    with("The owner approved another booking for the same time"), notWant: []string{"refund", "EUR back"},
		},
		{
			name: "booking canceled by the driver", template: email.TemplateBookingCanceled,
			data:    email.BookingCanceled{FirstName: "Anna", Booking: booking, ByDriver: true, Refund: refund},
			subject: "Booking canceled: Garage by the river, 24 Dec",
			want:    with("You canceled this booking.", "refunded"), notWant: []string{"sorry", "/explore"},
		},
		{
			name: "booking canceled for the driver", template: email.TemplateBookingCanceled,
			data:    email.BookingCanceled{FirstName: "Anna", Booking: booking},
			subject: "Booking canceled: Garage by the river, 24 Dec",
			want:    with("sorry", appURL+"/explore"), notWant: []string{"You canceled", "refund"},
		},
		{
			name: "booking over", template: email.TemplateBookingOver,
			data:    email.BookingOver{FirstName: "Anna", Booking: booking, UnsubscribeURL: appURL + "/unsubscribe/abc"},
			subject: "How was Garage by the river?",
			want:    []string{appURL + "/parking/reviews/leave/" + booking.ParkingID, appURL + "/unsubscribe/abc"},
		},
		{
			name: "parking reserved", template: email.TemplateParkingReserved,
			data:    email.ParkingReserved{FirstName: "Anna", DriverName: "Tom Reed", Booking: booking},
			subject: "New booking to approve: Garage by the river, 24 Dec", want: with("Tom Reed", appURL+"/bookings"),
		},
		{
			name: "parking canceled", template: email.TemplateParkingCanceled,
			data:    email.ParkingCanceled{FirstName: "Anna", DriverName: "Tom Reed", Booking: booking},
			subject: "Booking canceled: Garage by the river, 24 Dec", want: with("Tom Reed", appURL+"/bookings"),
		},
		{
			name: "parking removed", template: email.TemplateParkingRemoved,
			data:    email.ParkingRemoved{FirstName: "Anna", ParkingTitle: "Garage by the river"},
			subject: "Your listing was removed: Garage by the river", want: []string{"Hi Anna,", "administrator"},
		},
	}
}

func TestMailer_SendsEveryEmail(t *testing.T) {
	t.Parallel()

	for _, tc := range emailCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := newSMTPServer(t, smtpBehavior{})
			if err := newMailer(t, server, appURL).Send(t.Context(), recipient, tc.template, tc.data); err != nil {
				t.Fatalf("Send returned error: %v", err)
			}

			got := server.only(t)
			if got.subject != tc.subject {
				t.Errorf("expected subject %q, got %q", tc.subject, got.subject)
			}

			if len(got.html) >= gmailClipBytes {
				t.Errorf("the html is %d bytes, Gmail would clip it", len(got.html))
			}

			// The escaped apostrophe is right in HTML; compare what a reader sees.
			html := strings.ReplaceAll(got.html, "&#39;", "'")
			for part, body := range map[string]string{"plain": got.plain, "html": html} {
				for _, want := range append([]string{"support@parkly.test"}, tc.want...) {
					if !strings.Contains(body, want) {
						t.Errorf("%s: expected %q in:\n%s", part, want, body)
					}
				}

				for _, notWant := range append([]string{"<no value>", "ZgotmplZ"}, tc.notWant...) {
					if strings.Contains(body, notWant) {
						t.Errorf("%s: unexpected %q in:\n%s", part, notWant, body)
					}
				}
			}

			if strings.Contains(got.plain, "\n\n\n") {
				t.Errorf("plain: more than one blank line in a row in:\n%s", got.plain)
			}
		})
	}
}

func TestMailer_EveryTemplateHasACase(t *testing.T) {
	t.Parallel()

	tested := map[string]bool{"layout.tmpl": true}
	for _, tc := range emailCases() {
		tested[tc.template] = true
	}

	files, err := os.ReadDir("templates")
	if err != nil {
		t.Fatalf("read templates: %v", err)
	}

	for _, file := range files {
		if !tested[file.Name()] {
			t.Errorf("%s has no case in emailCases", file.Name())
		}
	}
}

func TestMailer_SetsHeaders(t *testing.T) {
	t.Parallel()

	server := newSMTPServer(t, smtpBehavior{})
	if err := newMailer(t, server, "").Send(t.Context(), recipient, email.TemplateUserWelcome, email.UserWelcome{}); err != nil {
		t.Fatalf("Send returned error: %v", err)
	}

	got := server.only(t)
	for name, want := range map[string]string{
		"To": "<" + recipient + ">", "Reply-To": "<support@parkly.test>", "Auto-Submitted": "auto-generated", "List-Unsubscribe": "",
	} {
		if value := got.header.Get(name); value != want {
			t.Errorf("expected %s %q, got %q", name, want, value)
		}
	}

	id := got.header.Get("Message-ID")
	if !strings.HasPrefix(id, "<") || !strings.HasSuffix(id, "@parkly.test>") {
		t.Errorf("unexpected Message-ID %q", id)
	}
}

func TestMailer_ReviewEmailNeedsUnsubscribeLink(t *testing.T) {
	t.Parallel()

	server := newSMTPServer(t, smtpBehavior{})
	mailer := newMailer(t, server, appURL)

	err := mailer.Send(t.Context(), recipient, email.TemplateBookingOver, email.BookingOver{Booking: testBooking()})
	if err == nil {
		t.Fatal("expected an error without an unsubscribe link")
	}

	err = mailer.Send(t.Context(), recipient, email.TemplateBookingOver,
		email.BookingOver{Booking: testBooking(), UnsubscribeURL: appURL + "/unsubscribe/abc"})
	if err != nil {
		t.Fatalf("Send returned error: %v", err)
	}

	got := server.only(t).header
	if got.Get("List-Unsubscribe") != "<"+appURL+"/unsubscribe/abc>" ||
		got.Get("List-Unsubscribe-Post") != "List-Unsubscribe=One-Click" {
		t.Errorf("unexpected unsubscribe headers: %v", got)
	}
}

func TestMailer_LeavesOutButtonsWithoutAppURL(t *testing.T) {
	t.Parallel()

	for _, tc := range emailCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := newSMTPServer(t, smtpBehavior{})
			if err := newMailer(t, server, "").Send(t.Context(), recipient, tc.template, tc.data); err != nil {
				t.Fatalf("Send returned error: %v", err)
			}

			got := server.only(t)
			if strings.Contains(got.html, `class="button"`) {
				t.Errorf("expected no button in:\n%s", got.html)
			}

			if strings.Contains(got.plain, "\n\n\n") {
				t.Errorf("plain: more than one blank line in a row in:\n%s", got.plain)
			}
		})
	}
}

func TestMailer_EscapesUserTextOnlyInHTML(t *testing.T) {
	t.Parallel()

	server := newSMTPServer(t, smtpBehavior{})
	data := email.ParkingRemoved{FirstName: "Zoë", ParkingTitle: "O'Brien's\r\nBcc: x@parkly.test <b>& Sons</b>"}

	if err := newMailer(t, server, appURL).Send(t.Context(), recipient, email.TemplateParkingRemoved, data); err != nil {
		t.Fatalf("Send returned error: %v", err)
	}

	got := server.only(t)
	if want := "Your listing was removed: O'Brien's Bcc: x@parkly.test <b>& Sons</b>"; got.subject != want {
		t.Errorf("expected subject %q, got %q", want, got.subject)
	}

	if got.header.Get("Bcc") != "" {
		t.Error("the title added a header")
	}

	if !strings.Contains(got.plain, "<b>& Sons</b>") || !strings.Contains(got.plain, "Hi Zoë,") {
		t.Errorf("expected the plain text as it was written, got:\n%s", got.plain)
	}

	if strings.Contains(got.html, "<b>") || !strings.Contains(got.html, "&lt;b&gt;&amp; Sons") {
		t.Errorf("expected the title to be escaped in the html, got:\n%s", got.html)
	}
}

func TestMailer_RejectsDataOfAnotherTemplate(t *testing.T) {
	t.Parallel()

	server := newSMTPServer(t, smtpBehavior{})

	err := newMailer(t, server, appURL).Send(t.Context(), recipient, email.TemplateBookingApproved, email.UserWelcome{FirstName: "Anna"})
	if err == nil {
		t.Fatal("expected an error")
	}

	if attempts, _ := server.received(); attempts != 0 {
		t.Errorf("expected nothing to be sent, got %d attempts", attempts)
	}
}

func TestMailer_Retries(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		behavior     smtpBehavior
		wantErr      bool
		wantAttempts int
		wantSent     int
	}{
		{
			name:     "sends on the third attempt",
			behavior: smtpBehavior{failures: 2, refusal: "451 try again later"}, wantAttempts: 3, wantSent: 1,
		},
		{
			name:     "returns the error of the last attempt",
			behavior: smtpBehavior{failures: 3, refusal: "451 try again later"}, wantErr: true, wantAttempts: 3,
		},
		{
			name:     "gives up when the server refuses for good",
			behavior: smtpBehavior{failures: 3, refusal: "550 no such user"}, wantErr: true, wantAttempts: 1,
		},
		{
			name:     "doesn't send an accepted email again when the connection breaks",
			behavior: smtpBehavior{hangUp: true}, wantAttempts: 1, wantSent: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := newSMTPServer(t, tc.behavior)

			err := newMailer(t, server, "").Send(t.Context(), recipient, email.TemplateUserWelcome, email.UserWelcome{})
			if (err != nil) != tc.wantErr {
				t.Fatalf("expected an error: %t, got %v", tc.wantErr, err)
			}

			if attempts, raw := server.received(); attempts != tc.wantAttempts || len(raw) != tc.wantSent {
				t.Errorf("expected %d attempts and %d emails, got %d and %d", tc.wantAttempts, tc.wantSent, attempts, len(raw))
			}
		})
	}
}

func TestMailer_StopsWhenTheContextEnds(t *testing.T) {
	t.Parallel()

	server := newSMTPServer(t, smtpBehavior{failures: 3, refusal: "451 try again later"})

	// Long enough for the first attempt, over before the second.
	ctx, cancel := context.WithTimeout(t.Context(), 250*time.Millisecond)
	defer cancel()

	err := newMailer(t, server, "").Send(ctx, recipient, email.TemplateUserWelcome, email.UserWelcome{})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected the context's error, got %v", err)
	}

	if attempts, _ := server.received(); attempts != 1 {
		t.Errorf("expected 1 attempt, got %d", attempts)
	}
}

func TestMailer_NeverSendsInClearTextUnlessToldTo(t *testing.T) {
	t.Parallel()

	https := httptest.NewTLSServer(nil)
	t.Cleanup(https.Close)

	testCases := []struct {
		name     string
		behavior smtpBehavior
		wantErr  string
	}{
		{name: "the server doesn't offer TLS", behavior: smtpBehavior{}, wantErr: "does not support STARTTLS"},
		{
			name:     "the server's certificate isn't trusted",
			behavior: smtpBehavior{startTLS: &tls.Config{Certificates: https.TLS.Certificates}}, wantErr: "certificate",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := newSMTPServer(t, tc.behavior)
			mailer := mustNew(t, mailerConfig(server))

			err := mailer.Send(t.Context(), recipient, email.TemplateUserWelcome, email.UserWelcome{})
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected an error with %q, got %v", tc.wantErr, err)
			}

			if attempts, _ := server.received(); attempts != 0 {
				t.Errorf("expected nothing to be sent, got %d attempts", attempts)
			}
		})
	}
}

func TestMailer_RejectsBadAddresses(t *testing.T) {
	t.Parallel()

	server := newSMTPServer(t, smtpBehavior{})

	cfg := mailerConfig(server)
	cfg.Sender = "Parkly"

	if _, err := email.New(cfg); err == nil {
		t.Error("expected New to reject a sender without an address")
	}

	for _, to := range []string{"", "anna", "anna@parkly.test, tom@parkly.test"} {
		err := newMailer(t, server, "").Send(t.Context(), to, email.TemplateUserWelcome, email.UserWelcome{})
		if err == nil {
			t.Errorf("expected Send to reject the recipient %q", to)
		}
	}

	if attempts, _ := server.received(); attempts != 0 {
		t.Errorf("expected nothing to be sent, got %d attempts", attempts)
	}
}
