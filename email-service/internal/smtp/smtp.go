package smtp

import (
	"fmt"
	"log"
	"net/smtp"
	"strings"

	"email-service/internal/config"
)

// SMTPService handles all email sending operations
type SMTPService struct {
	host     string
	port     int
	user     string
	password string
	from     string
	useTLS   bool
}

// NewSMTPService creates a new SMTP service instance
// Parameters:
//   - cfg: SMTP configuration from environment variables
//
// Example config:
//
//	SMTP_HOST=smtp.gmail.com
//	SMTP_PORT=587
//	SMTP_USER=your-email@gmail.com
//	SMTP_PASSWORD=your-app-password
//	SMTP_FROM=noreply@example.com
//	SMTP_TLS=true
func NewSMTPService(cfg config.SMTPConfig) *SMTPService {
	return &SMTPService{
		host:     cfg.Host,
		port:     cfg.Port,
		user:     cfg.User,
		password: cfg.Password,
		from:     cfg.From,
		useTLS:   cfg.TLS,
	}
}

// SendEmail sends an email to multiple recipients
//
// Parameters:
//   - recipients: slice of email addresses (e.g., []string{"user@example.com", "admin@example.com"})
//   - subject: email subject line
//   - htmlBody: HTML version of the email body
//   - textBody: Plain text version of the email body
//
// Returns:
//   - error: nil if successful, error otherwise
//
// SMTP Flow:
//  1. Build email headers (From, To, Subject, Content-Type)
//  2. Combine headers + body into complete email message
//  3. Connect to SMTP server with authentication
//  4. Send the message to server
//  5. Server delivers to all recipients
//
// Example:
//
//	err := smtpService.SendEmail(
//	    []string{"user@example.com"},
//	    "Welcome",
//	    "<h1>Welcome!</h1>",
//	    "Welcome!",
//	)
func (s *SMTPService) SendEmail(recipients []string, subject, htmlBody, textBody string) error {
	// 1. Validate input
	if len(recipients) == 0 {
		return fmt.Errorf("no recipients provided")
	}

	if subject == "" {
		return fmt.Errorf("subject cannot be empty")
	}

	if htmlBody == "" && textBody == "" {
		return fmt.Errorf("email body cannot be empty")
	}

	// 2. Build email message
	// Headers: metadata about the email
	headers := fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: multipart/alternative; boundary=\"boundary123\"\r\n\r\n",
		s.from,
		strings.Join(recipients, ", "),
		subject,
	)

	// 3. Build message body with both text and HTML versions
	// Multipart/alternative means email client chooses best version to display
	body := ""

	// Text version
	if textBody != "" {
		body += "--boundary123\r\n"
		body += "Content-Type: text/plain; charset=\"UTF-8\"\r\n\r\n"
		body += textBody + "\r\n\r\n"
	}

	// HTML version
	if htmlBody != "" {
		body += "--boundary123\r\n"
		body += "Content-Type: text/html; charset=\"UTF-8\"\r\n\r\n"
		body += htmlBody + "\r\n\r\n"
	}

	// End boundary
	body += "--boundary123--\r\n"

	// Complete email message
	message := headers + body

	// 4. Set up SMTP authentication
	// auth: credentials for logging into SMTP server
	// If user/password empty, auth is nil (anonymous connection)
	var auth smtp.Auth
	if s.user != "" && s.password != "" {
		auth = smtp.PlainAuth("", s.user, s.password, s.host)
	}

	// 5. Connect to SMTP server and send
	// Format: "host:port" (e.g., "smtp.gmail.com:587")
	addr := fmt.Sprintf("%s:%d", s.host, s.port)

	err := smtp.SendMail(
		addr,            // SMTP server address
		auth,            // Authentication credentials
		s.from,          // Sender email
		recipients,      // Recipient emails
		[]byte(message), // Email message
	)

	if err != nil {
		log.Printf("❌ Failed to send email to %v: %v", recipients, err)
		return fmt.Errorf("failed to send email: %w", err)
	}

	log.Printf("✅ Email sent successfully to %v", recipients)
	return nil
}

// SendEmailWithContext is an extended version with better error handling
// This version is useful for:
//   - Retries with timeout
//   - Detailed error messages
//   - Integration with worker pool
//
// Example:
//
//	result := smtpService.SendEmailWithContext(emailID, []string{"user@example.com"}, "Subject", "<h1>Hi</h1>", "Hi")
//	if !result.Success {
//	    log.Printf("Error sending %s: %s", emailID, result.Error)
//	}
type SendResult struct {
	Success bool
	Error   string
	EmailID string
}

func (s *SMTPService) SendEmailWithContext(emailID string, recipients []string, subject, htmlBody, textBody string) *SendResult {
	err := s.SendEmail(recipients, subject, htmlBody, textBody)
	if err != nil {
		return &SendResult{
			Success: false,
			Error:   err.Error(),
			EmailID: emailID,
		}
	}

	return &SendResult{
		Success: true,
		Error:   "",
		EmailID: emailID,
	}
}
