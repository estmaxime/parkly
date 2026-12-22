package email

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"time"

	htmltemplate "html/template"
	texttemplate "text/template"
)

const layoutFile = "templates/layout.tmpl"

var errNoUnsubscribeURL = errors.New("the email needs an unsubscribe link")

// content is a rendered email.
type content struct {
	subject   string
	plainBody string
	htmlBody  string
}

// button is a link to a screen of the app.
type button struct {
	Label string
	URL   string
}

// render fills templateFile with data. The subject and the plain text go
// through text/template: html/template would write O'Brien as O&#39;Brien.
func (m Mailer) render(templateFile string, data any) (content, error) {
	file := "templates/" + templateFile

	plain, err := texttemplate.New("email").Funcs(m.funcs()).ParseFS(templateFS, layoutFile, file)
	if err != nil {
		return content{}, fmt.Errorf("parse %s: %w", templateFile, err)
	}

	html, err := htmltemplate.New("email").Funcs(m.funcs()).ParseFS(templateFS, layoutFile, file)
	if err != nil {
		return content{}, fmt.Errorf("parse %s: %w", templateFile, err)
	}

	var subject, plainBody, htmlBody bytes.Buffer

	if err = plain.ExecuteTemplate(&subject, "subject", data); err != nil {
		return content{}, fmt.Errorf("render subject: %w", err)
	}

	if err = plain.ExecuteTemplate(&plainBody, "plainBody", data); err != nil {
		return content{}, fmt.Errorf("render plain body: %w", err)
	}

	if err = html.ExecuteTemplate(&htmlBody, "htmlBody", data); err != nil {
		return content{}, fmt.Errorf("render html body: %w", err)
	}

	return content{
		// A listing's title is the owner's text: keep the subject on one line.
		subject:   strings.Join(strings.Fields(subject.String()), " "),
		plainBody: strings.TrimSpace(plainBody.String()) + "\n",
		htmlBody:  strings.TrimSpace(htmlBody.String()) + "\n",
	}, nil
}

// funcs are the functions the templates call.
func (m Mailer) funcs() map[string]any {
	return map[string]any{
		"supportEmail": func() string { return m.supportEmail },
		// button returns nil without an app URL, so {{with button ...}} is skipped.
		"button": func(label string, path ...string) *button {
			if m.appURL == "" {
				return nil
			}

			return &button{Label: label, URL: m.appURL + strings.Join(path, "")}
		},
		"date":     func(t time.Time) string { return t.Format("2 Jan") },
		"datetime": func(t time.Time) string { return t.Format("Mon, 2 Jan 2006, 15:04 MST") },
		// html/template drops comments, and Outlook for Windows reads these: it
		// ignores max-width, so it gets a table of a fixed width instead.
		"outlookOpen": func() htmltemplate.HTML {
			return `<!--[if mso]><table role="presentation" width="600" align="center"><tr><td><![endif]-->`
		},
		"outlookClose": func() htmltemplate.HTML {
			return `<!--[if mso]></td></tr></table><![endif]-->`
		},
	}
}

// unsubscribeURL returns the unsubscribe link of an email that has to have one,
// and "" for every other email.
func unsubscribeURL(data any) (string, error) {
	optional, ok := data.(interface{ ListUnsubscribe() string })
	if !ok {
		return "", nil
	}

	url := optional.ListUnsubscribe()
	if url == "" {
		return "", errNoUnsubscribeURL
	}

	return url, nil
}
