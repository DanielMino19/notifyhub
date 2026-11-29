package message

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/DanielMino19/notifyhub/internal/config"
	"github.com/DanielMino19/notifyhub/internal/dispatcher"
)

const (
	maxFailedAttempts = 3
	successCooldown   = 5 * time.Minute
	baseBackoff       = 5 * time.Minute
	maxBackoff        = 24 * time.Hour
)

// attemptDecision is an internal type used by evaluateIdempotency.
type attemptDecision struct {
	attemptNum int
	skip       bool
	reason     string
}

// Service contains the business logic for the message domain.
type Service struct {
	repo Repository
	cfg  *config.Config
}

// NewService returns a new Service.
func NewService(repo Repository, cfg *config.Config) *Service {
	return &Service{repo: repo, cfg: cfg}
}

func (s *Service) CreateMessage(ctx context.Context, tenantID, content string) (Message, error) {
	return s.repo.CreateMessage(ctx, tenantID, content)
}

func (s *Service) ListMessages(ctx context.Context, tenantID string, limit, offset int) ([]Message, int, error) {
	return s.repo.ListMessages(ctx, tenantID, limit, offset)
}

func (s *Service) GetMessageByID(ctx context.Context, tenantID, id string) (Message, error) {
	return s.repo.GetMessageByID(ctx, tenantID, id)
}

func (s *Service) DeleteMessage(ctx context.Context, tenantID, id string) error {
	return s.repo.DeleteMessage(ctx, tenantID, id)
}

// ownMessage verifies that the message belongs to the tenant.
func (s *Service) ownMessage(ctx context.Context, tenantID, messageID string) error {
	if _, err := s.repo.GetMessageByID(ctx, tenantID, messageID); err != nil {
		return fmt.Errorf("message not found: %w", err)
	}
	return nil
}

func (s *Service) AddTarget(ctx context.Context, tenantID, messageID, contactID, channelID string) (MessageTarget, error) {
	if err := s.ownMessage(ctx, tenantID, messageID); err != nil {
		return MessageTarget{}, err
	}
	return s.repo.AddTarget(ctx, messageID, contactID, channelID)
}

func (s *Service) ListTargets(ctx context.Context, tenantID, messageID string) ([]MessageTarget, error) {
	if err := s.ownMessage(ctx, tenantID, messageID); err != nil {
		return nil, err
	}
	return s.repo.ListTargets(ctx, messageID)
}

func (s *Service) GetTargetByID(ctx context.Context, tenantID, messageID, targetID string) (MessageTarget, error) {
	if err := s.ownMessage(ctx, tenantID, messageID); err != nil {
		return MessageTarget{}, err
	}
	return s.repo.GetTargetByID(ctx, messageID, targetID)
}

func (s *Service) ListAttempts(ctx context.Context, tenantID, messageID, targetID string) ([]DeliveryAttempt, error) {
	if _, err := s.GetTargetByID(ctx, tenantID, messageID, targetID); err != nil {
		return nil, err
	}
	return s.repo.ListAttempts(ctx, targetID)
}

// Send dispatches a message to all its targets applying idempotency and backoff rules.
// Rules per target:
//   - No previous attempt        → dispatch
//   - Last = success, < 5min     → skip (idempotency)
//   - Last = success, >= 5min    → allow resend
//   - Last = failed, count < 3   → retry immediately
//   - Last = failed, count >= 3  → exponential backoff: 5min × 2^(count-3), capped at 24h; skip if not past
func (s *Service) Send(ctx context.Context, tenantID, messageID string) ([]SendResult, error) {
	msg, err := s.repo.GetMessageByID(ctx, tenantID, messageID)
	if err != nil {
		return nil, fmt.Errorf("message not found: %w", err)
	}

	targets, err := s.repo.ListTargets(ctx, msg.ID)
	if err != nil {
		return nil, fmt.Errorf("list targets: %w", err)
	}

	results := make([]SendResult, 0, len(targets))
	anyFailed := false

	for _, target := range targets {
		decision := s.evaluateIdempotency(ctx, target)
		if decision.skip {
			results = append(results, SendResult{TargetID: target.ID, Status: "skipped", Response: decision.reason})
			continue
		}

		// Resolve channel type and contact address
		chType, err := s.repo.GetChannelType(ctx, target.ChannelID)
		if err != nil {
			results = append(results, s.recordAttempt(ctx, target, decision.attemptNum, AttemptStatusFailed, fmt.Sprintf("resolve channel type: %v", err)))
			anyFailed = true
			continue
		}

		toAddr, err := s.repo.GetContactChannelValue(ctx, target.ContactID, chType)
		if err != nil {
			results = append(results, s.recordAttempt(ctx, target, decision.attemptNum, AttemptStatusFailed, fmt.Sprintf("resolve contact address: %v", err)))
			anyFailed = true
			continue
		}

		disp, err := dispatcher.New(chType, s.cfg)
		if err != nil {
			results = append(results, s.recordAttempt(ctx, target, decision.attemptNum, AttemptStatusFailed, fmt.Sprintf("create dispatcher: %v", err)))
			anyFailed = true
			continue
		}

		sendErr := disp.Send(toAddr, msg.Content)
		if sendErr != nil {
			results = append(results, s.recordAttempt(ctx, target, decision.attemptNum, AttemptStatusFailed, sendErr.Error()))
			anyFailed = true
		} else {
			results = append(results, s.recordAttempt(ctx, target, decision.attemptNum, AttemptStatusSuccess, "ok"))
		}
	}

	// Update overall message status
	newStatus := StatusSent
	if anyFailed {
		newStatus = StatusFailed
	}
	if err := s.repo.UpdateMessageStatus(ctx, msg.ID, newStatus); err != nil {
		log.Printf("update message %s status: %v", msg.ID, err)
	}

	return results, nil
}

// evaluateIdempotency loads the attempt history of a target and applies decide.
func (s *Service) evaluateIdempotency(ctx context.Context, target MessageTarget) attemptDecision {
	last, exists, err := s.repo.LastAttempt(ctx, target.ID)
	if err != nil {
		return attemptDecision{skip: true, reason: fmt.Sprintf("cannot read attempt history: %v", err)}
	}
	count, err := s.repo.CountAttempts(ctx, target.ID)
	if err != nil {
		return attemptDecision{skip: true, reason: fmt.Sprintf("cannot count attempts: %v", err)}
	}
	var lastPtr *DeliveryAttempt
	if exists {
		lastPtr = &last
	}
	return decide(lastPtr, count, time.Now())
}

// backoffFor returns the wait time after count failed attempts (count >= maxFailedAttempts):
// baseBackoff * 2^(count-maxFailedAttempts), capped at maxBackoff.
func backoffFor(count int) time.Duration {
	exp := count - maxFailedAttempts
	if exp < 0 {
		exp = 0
	}
	// Cap the exponent first so the shift cannot overflow.
	if exp > 10 {
		return maxBackoff
	}
	d := baseBackoff << uint(exp)
	if d > maxBackoff {
		return maxBackoff
	}
	return d
}

// decide is the pure idempotency/retry policy. last is nil when the target has never been attempted.
func decide(last *DeliveryAttempt, count int, now time.Time) attemptDecision {
	if last == nil {
		return attemptDecision{attemptNum: 1}
	}

	since := now.Sub(last.CreatedAt)

	if last.Status == AttemptStatusSuccess {
		if since < successCooldown {
			return attemptDecision{
				skip:   true,
				reason: fmt.Sprintf("last delivery was successful %.0f seconds ago; wait %.0f more seconds", since.Seconds(), (successCooldown - since).Seconds()),
			}
		}
		return attemptDecision{attemptNum: count + 1}
	}

	// last = failed
	if count < maxFailedAttempts {
		return attemptDecision{attemptNum: count + 1}
	}

	backoff := backoffFor(count)
	if since < backoff {
		return attemptDecision{
			skip:   true,
			reason: fmt.Sprintf("too many failed attempts (%d); next retry in %.0f seconds", count, (backoff - since).Seconds()),
		}
	}
	return attemptDecision{attemptNum: count + 1}
}

func (s *Service) recordAttempt(ctx context.Context, target MessageTarget, attemptNum int, status, response string) SendResult {
	targetStatus := StatusSent
	if status == AttemptStatusFailed {
		targetStatus = StatusFailed
	}
	if err := s.repo.UpdateTargetStatus(ctx, target.ID, targetStatus); err != nil {
		log.Printf("update target %s status: %v", target.ID, err)
	}
	if _, err := s.repo.AddAttempt(ctx, target.ID, attemptNum, status, response); err != nil {
		log.Printf("record attempt for target %s: %v", target.ID, err)
	}
	return SendResult{TargetID: target.ID, Status: status, Response: response}
}
