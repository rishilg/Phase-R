package utils

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/smtp"
	"strings"

	"github.com/go-chassis/go-archaius"
)

// Mailer holds the SMTP configuration used to send emails.
type Mailer struct {
	Host     string // SMTP server host (e.g., smtp.gmail.com)
	Port     int    // SMTP server port (usually 587 for TLS)
	Password string // SMTP password or app-specific password
	From     string // Sender email address
}

// MailResult represents the result of an email send attempt.
type MailResult struct {
	Success bool   // Whether the email was sent successfully
	Data    string // Additional success message
	Error   error  // Error if email sending failed
}

// NewMailer initializes a Mailer using values from Archaius config.
func NewMailer() *Mailer {
	return &Mailer{
		Host:     archaius.GetString("mailer.smtpHost", "smtp.gmail.com"),
		Port:     archaius.GetInt("mailer.smtpPort", 587),
		Password: archaius.GetString("mailer.passwd", ""),
		From:     archaius.GetString("mailer.from", ""),
	}
}

// SendMail sends an email with HTML content to the specified recipients.
//
// Parameters:
//   - to: list of recipient email addresses
//   - subject: subject of the email
//   - htmlBody: HTML body of the email
//
// Returns:
//   - MailResult indicating success/failure and error details
func (m *Mailer) SendMail(to []string, subject, htmlBody string) MailResult {
	// Set up SMTP authentication
	auth := smtp.PlainAuth("", m.From, m.Password, m.Host)

	// Build email headers
	header := map[string]string{
		"From":         m.From,
		"To":           strings.Join(to, ","),
		"Subject":      subject,
		"MIME-Version": "1.0",
		"Content-Type": "text/html; charset=\"UTF-8\"",
	}

	// Build the full email message
	var msgBuilder strings.Builder
	for k, v := range header {
		msgBuilder.WriteString(fmt.Sprintf("%s: %s\r\n", k, v))
	}
	msgBuilder.WriteString("\r\n" + htmlBody)

	// Define SMTP address
	addr := fmt.Sprintf("%s:%d", m.Host, m.Port)

	// Configure TLS
	tlsconfig := &tls.Config{
		MinVersion:         tls.VersionTLS12, // Enforce minimum TLS 1.2
		InsecureSkipVerify: false,
		ServerName:         m.Host,
	}

	// Establish TLS connection
	conn, err := tls.Dial("tcp", addr, tlsconfig)
	if err != nil {
		log.Println("TLS dial error:", err)
		return MailResult{Success: false, Error: err}
	}

	// Create new SMTP client from the TLS connection
	c, err := smtp.NewClient(conn, m.Host)
	if err != nil {
		log.Println("SMTP client error:", err)
		return MailResult{Success: false, Error: err}
	}
	defer func() { _ = c.Close() }()

	// Authenticate with the SMTP server
	if err = c.Auth(auth); err != nil {
		return MailResult{Success: false, Error: err}
	}

	// Set the sender address
	if err = c.Mail(m.From); err != nil {
		return MailResult{Success: false, Error: err}
	}

	// Add all recipient addresses
	for _, addr := range to {
		if err = c.Rcpt(addr); err != nil {
			return MailResult{Success: false, Error: err}
		}
	}

	// Get the writer for the message body
	w, err := c.Data()
	if err != nil {
		return MailResult{Success: false, Error: err}
	}

	// Write the full email message
	_, err = w.Write([]byte(msgBuilder.String()))
	if err != nil {
		return MailResult{Success: false, Error: err}
	}

	// Close the message writer
	err = w.Close()
	if err != nil {
		return MailResult{Success: false, Error: err}
	}

	// Successfully sent
	return MailResult{Success: true, Data: "Email sent successfully"}
}
