package services

import (
	"context"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

type contractStub struct{ stub }

func (contractStub) CompareContract(_ context.Context, req app.ContractRequest) (app.ContractReport, error) {
	return app.ContractReport{ContractInfo: app.ContractInfo{Path: req.Path}}, nil
}

func TestContractsPassesRequestsOn(t *testing.T) {
	contracts := NewContracts(contractStub{}, func() (string, error) { return "api.yaml", nil })
	path, err := contracts.ChooseContract()
	if err != nil {
		t.Fatal(err)
	}
	report, err := contracts.CompareContract(context.Background(), app.ContractRequest{Path: path})
	if err != nil || report.Path != "api.yaml" {
		t.Errorf("report %+v, %v", report, err)
	}
}
