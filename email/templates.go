package email

import (
	"bytes"
	"fmt"
	htmltmpl "html/template"
	"sync"
	texttmpl "text/template"
)

// Template defines a compiled email subject, HTML body, and plain-text body.
type Template struct {
	Subject *texttmpl.Template
	HTML    *htmltmpl.Template
	Text    *texttmpl.Template
}

// TemplateRegistry stores reusable Go templates for transactional emails.
type TemplateRegistry struct {
	mu        sync.RWMutex
	templates map[string]Template
}

// DefaultTemplates returns a registry preloaded with BizFlash-ready transactional templates:
// "welcome", "license_key", "order_confirmation", "subscription_renewal", "payment_failed", and "test_email".
func DefaultTemplates() *TemplateRegistry {
	r := &TemplateRegistry{
		templates: make(map[string]Template),
	}
	_ = r.Register("test_email",
		`{{.Subject}}`,
		emailShell("SMTP Test Successful", "#0066FF", `
			<h2 style="margin:0 0 12px;font-size:18px;color:#0f172a;">Connection Verified</h2>
			<p style="margin:0 0 16px;color:#334155;">{{.Note}}</p>
			<table style="width:100%;border-collapse:collapse;background:#f8fafc;border-radius:6px;overflow:hidden;font-size:13px;">
				<tr><td style="padding:10px 14px;color:#64748b;border-bottom:1px solid #e2e8f0;">SMTP Host</td><td style="padding:10px 14px;font-weight:600;border-bottom:1px solid #e2e8f0;">{{.Host}}:{{.Port}}</td></tr>
				<tr><td style="padding:10px 14px;color:#64748b;border-bottom:1px solid #e2e8f0;">Encryption</td><td style="padding:10px 14px;font-weight:600;border-bottom:1px solid #e2e8f0;">{{.Encryption}}</td></tr>
				<tr><td style="padding:10px 14px;color:#64748b;">Sent At</td><td style="padding:10px 14px;font-weight:600;">{{.SentAt}}</td></tr>
			</table>
		`),
		"SMTP Test Successful\n\n{{.Note}}\nHost: {{.Host}}:{{.Port}} ({{.Encryption}})\nSent At: {{.SentAt}}",
	)

	_ = r.Register("welcome",
		`Welcome to {{if .AppName}}{{.AppName}}{{else}}BizFlash{{end}}`,
		emailShell("Welcome Aboard", "#0066FF", `
			<h2 style="margin:0 0 12px;font-size:18px;color:#0f172a;">Hello {{.UserName}},</h2>
			<p style="margin:0 0 16px;color:#334155;">Thank you for creating an account with {{if .AppName}}{{.AppName}}{{else}}BizFlash{{end}}.</p>
			{{if .LoginURL}}<p style="margin:20px 0;"><a href="{{.LoginURL}}" style="display:inline-block;padding:11px 22px;background:#0066FF;color:#ffffff;text-decoration:none;border-radius:6px;font-weight:600;">Sign In to Your Account</a></p>{{end}}
		`),
		"Hello {{.UserName}},\n\nWelcome to {{if .AppName}}{{.AppName}}{{else}}BizFlash{{end}}.\n{{if .LoginURL}}Sign in: {{.LoginURL}}{{end}}",
	)

	_ = r.Register("license_key",
		`Your License Key for {{.ProductName}}`,
		emailShell("License Key Delivered", "#4F46E5", `
			<h2 style="margin:0 0 12px;font-size:18px;color:#0f172a;">Your {{.ProductName}} License</h2>
			<div style="background:#f8fafc;border:2px dashed #4F46E5;border-radius:8px;padding:18px;text-align:center;margin:18px 0;">
				<div style="font-size:12px;color:#64748b;text-transform:uppercase;letter-spacing:0.08em;">License Key</div>
				<div style="font-family:monospace;font-size:20px;font-weight:700;color:#4F46E5;letter-spacing:2px;margin-top:6px;">{{.LicenseKey}}</div>
			</div>
			<p style="margin:0 0 12px;color:#334155;"><strong>Validity:</strong> {{if .ExpiryDate}}Expires on {{.ExpiryDate}}{{else}}Perpetual / Lifetime{{end}}</p>
			{{if .ActivationURL}}<p style="margin:20px 0;"><a href="{{.ActivationURL}}" style="display:inline-block;padding:11px 22px;background:#4F46E5;color:#ffffff;text-decoration:none;border-radius:6px;font-weight:600;">Open Activation Guide</a></p>{{end}}
		`),
		"Your {{.ProductName}} License Key: {{.LicenseKey}}\nValidity: {{if .ExpiryDate}}Expires on {{.ExpiryDate}}{{else}}Perpetual{{end}}",
	)

	_ = r.Register("order_confirmation",
		`Order Confirmation - #{{.OrderNumber}}`,
		emailShell("Order Confirmed", "#10B981", `
			<h2 style="margin:0 0 12px;font-size:18px;color:#0f172a;">Thank you for your order!</h2>
			<p style="margin:0 0 8px;color:#334155;"><strong>Order Number:</strong> #{{.OrderNumber}}</p>
			<p style="margin:0 0 16px;color:#334155;"><strong>Total Amount:</strong> {{.Total}}</p>
			{{if .OrderURL}}<p style="margin:20px 0;"><a href="{{.OrderURL}}" style="display:inline-block;padding:11px 22px;background:#10B981;color:#ffffff;text-decoration:none;border-radius:6px;font-weight:600;">View Order Details</a></p>{{end}}
		`),
		"Order Confirmed: #{{.OrderNumber}}\nTotal: {{.Total}}\n{{if .OrderURL}}Details: {{.OrderURL}}{{end}}",
	)

	_ = r.Register("subscription_renewal",
		`Subscription Renewed - {{.ProductName}}`,
		emailShell("Subscription Renewed", "#10B981", `
			<h2 style="margin:0 0 12px;font-size:18px;color:#0f172a;">{{.ProductName}} Renewed</h2>
			<p style="margin:0 0 8px;color:#334155;"><strong>Amount:</strong> {{.Amount}}</p>
			<p style="margin:0 0 16px;color:#334155;"><strong>Next Renewal Date:</strong> {{.RenewalDate}}</p>
		`),
		"Your {{.ProductName}} subscription has been renewed for {{.Amount}}. Next renewal: {{.RenewalDate}}.",
	)

	_ = r.Register("payment_failed",
		`Payment Failed - Action Required ({{.ProductName}})`,
		emailShell("Payment Failed", "#EF4444", `
			<h2 style="margin:0 0 12px;font-size:18px;color:#0f172a;">Action Required</h2>
			<p style="margin:0 0 16px;color:#334155;">We could not process your payment for <strong>{{.ProductName}}</strong>. Please update your payment method to avoid interruption.</p>
			{{if .RetryURL}}<p style="margin:20px 0;"><a href="{{.RetryURL}}" style="display:inline-block;padding:11px 22px;background:#EF4444;color:#ffffff;text-decoration:none;border-radius:6px;font-weight:600;">Retry Payment</a></p>{{end}}
		`),
		"Payment failed for {{.ProductName}}. Please retry: {{.RetryURL}}",
	)

	return r
}

// Register compiles and stores a named email template.
func (r *TemplateRegistry) Register(name, subjectSrc, htmlSrc, textSrc string) error {
	sub, err := texttmpl.New(name + "_subject").Parse(subjectSrc)
	if err != nil {
		return fmt.Errorf("email: parse subject template %q: %w", name, err)
	}
	ht, err := htmltmpl.New(name + "_html").Parse(htmlSrc)
	if err != nil {
		return fmt.Errorf("email: parse html template %q: %w", name, err)
	}
	tx, err := texttmpl.New(name + "_text").Parse(textSrc)
	if err != nil {
		return fmt.Errorf("email: parse text template %q: %w", name, err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.templates[name] = Template{Subject: sub, HTML: ht, Text: tx}
	return nil
}

// Render executes a named template with data.
func (r *TemplateRegistry) Render(name string, data any) (subject, htmlBody, textBody string, err error) {
	r.mu.RLock()
	t, ok := r.templates[name]
	r.mu.RUnlock()
	if !ok {
		return "", "", "", fmt.Errorf("email: template %q not found", name)
	}
	var sb, hb, tb bytes.Buffer
	if err := t.Subject.Execute(&sb, data); err != nil {
		return "", "", "", fmt.Errorf("email: render subject %q: %w", name, err)
	}
	if err := t.HTML.Execute(&hb, data); err != nil {
		return "", "", "", fmt.Errorf("email: render html %q: %w", name, err)
	}
	if err := t.Text.Execute(&tb, data); err != nil {
		return "", "", "", fmt.Errorf("email: render text %q: %w", name, err)
	}
	return sb.String(), hb.String(), tb.String(), nil
}

func emailShell(bannerTitle, accentHex, innerHTML string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<body style="margin:0;padding:24px;background:#f1f5f9;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;line-height:1.6;color:#1e293b;">
  <div style="max-width:600px;margin:0 auto;background:#ffffff;border-radius:10px;overflow:hidden;border:1px solid #e2e8f0;">
    <div style="background:%s;color:#ffffff;padding:22px 28px;">
      <h1 style="margin:0;font-size:20px;font-weight:700;">%s</h1>
    </div>
    <div style="padding:28px;">%s</div>
    <div style="padding:16px 28px;background:#f8fafc;border-top:1px solid #e2e8f0;font-size:12px;color:#64748b;text-align:center;">
      Sent via GoBizKit &middot; BizFlash
    </div>
  </div>
</body>
</html>`, accentHex, bannerTitle, innerHTML)
}
