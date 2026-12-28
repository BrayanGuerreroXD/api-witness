package services

import (
	"context"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// FilePicker asks the person for a file; "" means they chose none.
type FilePicker func() (string, error)

// Contracts binds app.Contracts.
type Contracts struct {
	service app.Contracts
	pick    FilePicker
}

// NewContracts returns the binding. pick comes from the window.
func NewContracts(service app.Contracts, pick FilePicker) *Contracts {
	return &Contracts{service: service, pick: pick}
}

// ChooseContract opens the native file picker.
func (c *Contracts) ChooseContract() (string, error) {
	return c.pick()
}

// ImportContract checks a contract and keeps it with the project.
func (c *Contracts) ImportContract(ctx context.Context, req app.ContractRequest) (app.ContractInfo, error) {
	return c.service.ImportContract(ctx, req)
}

// CompareContract compares a contract with what the code says.
func (c *Contracts) CompareContract(ctx context.Context, req app.ContractRequest) (app.ContractReport, error) {
	return c.service.CompareContract(ctx, req)
}

// RemoveContract forgets the imported contract.
func (c *Contracts) RemoveContract(ctx context.Context, req app.ProjectRequest) error {
	return c.service.RemoveContract(ctx, req)
}
