// Package email queues emails in the database and sends them over SMTP.
package email

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	gomail "github.com/wneessen/go-mail"

	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
)

const (
	maxAttempts     = 8
	sendTimeout     = 20 * time.Second
	implicitTLSPort = 465
)

// Config holds the SMTP settings.
type Config struct {
	Host       string
	Port       int
	Username   string // Empty for a server without a login.
	Password   string
	From       string // Such as "Cura Sathi <hello@example.com>".
	RequireTLS bool
}

// Message is a plain text email.
type Message struct {
	EnquiryID *int64 // Erasing the enquiry deletes the email as well.
	To        string
	Subject   string
	Body      string
}

// Enqueue stores a message for sending. Pass the queries of a transaction to
// send it only if the rest of the transaction succeeds.
func Enqueue(ctx context.Context, q *db.Queries, msg Message) error {
	if err := q.CreateEmail(ctx, db.CreateEmailParams{
		EnquiryID: msg.EnquiryID,
		Recipient: msg.To,
		Subject:   msg.Subject,
		Body:      msg.Body,
	}); err != nil {
		return fmt.Errorf("queue email: %w", err)
	}

	return nil
}

// Service sends queued emails.
type Service struct {
	queries *db.Queries
	logger  *slog.Logger
	client  *gomail.Client
	from    string
	domain  string // The part of the sender's address after the "@".
}

// NewService returns a Service that sends through the server in cfg. It does not
// connect until there is something to send.
func NewService(pool *pgxpool.Pool, logger *slog.Logger, cfg Config) (*Service, error) {
	from, err := mail.ParseAddress(cfg.From)
	if err != nil {
		return nil, fmt.Errorf("parse sender: %w", err)
	}

	options := []gomail.Option{gomail.WithPort(cfg.Port), gomail.WithTimeout(sendTimeout)}

	switch {
	case cfg.Port == implicitTLSPort:
		options = append(options, gomail.WithSSL())
	case cfg.RequireTLS:
		options = append(options, gomail.WithTLSPolicy(gomail.TLSMandatory))
	default:
		options = append(options, gomail.WithTLSPolicy(gomail.TLSOpportunistic))
	}

	if cfg.Username != "" {
		options = append(options,
			gomail.WithSMTPAuth(gomail.SMTPAuthAutoDiscover),
			gomail.WithUsername(cfg.Username),
			gomail.WithPassword(cfg.Password),
		)
	}

	client, err := gomail.NewClient(cfg.Host, options...)
	if err != nil {
		return nil, fmt.Errorf("create smtp client: %w", err)
	}

	return &Service{
		queries: db.New(pool),
		logger:  logger,
		client:  client,
		from:    cfg.From,
		domain:  from.Address[strings.LastIndex(from.Address, "@")+1:],
	}, nil
}

// SendDue sends queued emails until none are due. It stops at the first one that
// fails, because the next would most likely fail too.
func (s *Service) SendDue(ctx context.Context) error {
	for ctx.Err() == nil {
		email, err := s.queries.ClaimDueEmail(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("claim email: %w", err)
		}

		// A shutdown lets the current email finish, so it is not sent twice.
		sent, err := s.sendOne(context.WithoutCancel(ctx), email)
		if err != nil || !sent {
			return err
		}
	}

	return nil
}

func (s *Service) sendOne(ctx context.Context, email db.Email) (sent bool, err error) {
	sendErr := s.deliver(ctx, email)
	if sendErr == nil {
		if err := s.queries.MarkEmailSent(ctx, email.ID); err != nil {
			return false, fmt.Errorf("mark email %d sent: %w", email.ID, err)
		}

		return true, nil
	}

	// Mail servers repeat the address in their errors. Logs outlive an erased
	// enquiry, so it must not end up there.
	reason := strings.ReplaceAll(sendErr.Error(), email.Recipient, "<recipient>")
	isFinal := email.Attempts >= maxAttempts

	level := slog.LevelWarn
	if isFinal {
		level = slog.LevelError
	}

	s.logger.Log(ctx, level, "email not sent",
		"email_id", email.ID, "attempt", email.Attempts, "gave_up", isFinal, "error", reason)

	if err := s.queries.MarkEmailAttemptFailed(ctx, db.MarkEmailAttemptFailedParams{
		ID:        email.ID,
		LastError: reason,
		IsFinal:   isFinal,
	}); err != nil {
		return false, fmt.Errorf("mark email %d failed: %w", email.ID, err)
	}

	return false, nil
}

func (s *Service) deliver(ctx context.Context, email db.Email) error {
	msg := gomail.NewMsg()

	if err := msg.From(s.from); err != nil {
		return fmt.Errorf("set sender: %w", err)
	}

	if err := msg.To(email.Recipient); err != nil {
		return fmt.Errorf("set recipient: %w", err)
	}

	msg.Subject(email.Subject)
	msg.SetDate()
	// The same on every attempt, so a mail server can drop a repeat.
	msg.SetMessageIDWithValue(fmt.Sprintf("email-%d@%s", email.ID, s.domain))
	msg.SetBodyString(gomail.TypeTextPlain, email.Body)

	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()

	// An error while saying goodbye to the server does not undo the delivery.
	if err := s.client.DialAndSendWithContext(ctx, msg); err != nil && !msg.IsDelivered() {
		return err
	}

	return nil
}

// DeleteOld removes emails that were sent, or given up on, over 30 days ago.
func (s *Service) DeleteOld(ctx context.Context) error {
	if _, err := s.queries.DeleteOldEmails(ctx); err != nil {
		return fmt.Errorf("delete old emails: %w", err)
	}

	return nil
}
