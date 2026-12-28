package core

import (
	"context"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/investigate/agents"
)

// billing is who pays for the next run of an agent, under the setting of the
// user (agents.billing).
type billing struct {
	setting string
	bill    agents.Bill
}

func (s *Service) billing(ctx context.Context, a agents.Adapter, status agents.Status) (billing, error) {
	cfg, err := s.config()
	if err != nil {
		return billing{}, err
	}
	allowAPI := cfg.Agents.Billing == config.BillingAny
	return billing{setting: cfg.Agents.Billing, bill: a.Billing(ctx, status, allowAPI)}, nil
}

const (
	paidBySubscription = "uses your Claude subscription"
	paidByUse          = "billed by API use"
)

// label says who pays, in the words every surface shows.
func (b billing) label() string {
	if b.bill.Subscription {
		return paidBySubscription
	}
	return paidByUse
}

// blocked says why nothing may be launched, or "".
func (b billing) blocked() string {
	if b.setting == config.BillingAny || b.bill.Subscription {
		return ""
	}
	return "not launched: " + b.bill.Reason + "; agents.billing is " + config.BillingSubscription +
		", which allows only a subscription"
}

// terms is what a consent was given for: the setting and who pays. Consent
// given for other terms does not count.
func (b billing) terms() string { return b.setting + "|" + b.label() + "|" }

const billingHint = "sign in with your subscription (claude auth login), or accept API billing with " +
	"under Settings, Agent billing, or with apiwitness config set agents.billing any"

func refusedByBilling(name, reason string) error {
	return failure(app.CodeBlockedByPolicy, name+" "+reason, billingHint)
}
