package services

import (
	"context"
	"sync"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// InvestigationProgressEvent is the event that carries the progress of an
// investigation.
const InvestigationProgressEvent = "investigation:progress"

// InvestigationProgress is one progress event of one investigation.
type InvestigationProgress struct {
	// OperationID is the id the interface gave to the call of Investigate.
	OperationID string `json:"operation_id"`
	// Progress is what the core reported.
	Progress app.Progress `json:"progress"`
}

// Investigations binds what a person does with app.Investigations. Traces are
// submitted by agents only, never from the window.
type Investigations struct {
	service app.Investigations
	emit    Emitter

	mu      sync.Mutex // guards running
	running map[string]context.CancelFunc
	ended   sync.WaitGroup
}

// NewInvestigations returns the binding.
func NewInvestigations(service app.Investigations, emit Emitter) *Investigations {
	return &Investigations{service: service, emit: emit, running: map[string]context.CancelFunc{}}
}

// GetConsent returns the notice the person reads before an agent runs.
func (i *Investigations) GetConsent(ctx context.Context, req app.ConsentRequest) (app.ConsentView, error) {
	return i.service.GetConsent(ctx, req)
}

// AcceptConsent records that the person accepted the notice.
func (i *Investigations) AcceptConsent(ctx context.Context, req app.ConsentRequest) (app.ConsentView, error) {
	return i.service.AcceptConsent(ctx, req)
}

// Investigate has an agent follow one gap. It returns only after the agent and
// its processes have ended.
func (i *Investigations) Investigate(ctx context.Context, operationID string,
	req app.InvestigateRequest,
) (app.InvestigationView, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	i.mu.Lock()
	if _, taken := i.running[operationID]; taken {
		i.mu.Unlock()
		return app.InvestigationView{}, app.Error{Code: app.CodeBusy, Message: "this investigation is running"}
	}
	i.running[operationID] = cancel
	i.ended.Add(1)
	i.mu.Unlock()
	defer func() {
		i.mu.Lock()
		delete(i.running, operationID)
		i.mu.Unlock()
		i.ended.Done()
	}()
	return i.service.Investigate(ctx, req, func(progress app.Progress) {
		i.emit(InvestigationProgressEvent, InvestigationProgress{OperationID: operationID, Progress: progress})
	})
}

// Stop ends the agent of one investigation; an unknown id does nothing.
func (i *Investigations) Stop(operationID string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if cancel := i.running[operationID]; cancel != nil {
		cancel()
	}
}

// StopAll ends every investigation and waits for the agents to be gone, so
// that none outlives the window.
//
//wails:ignore
func (i *Investigations) StopAll() {
	i.mu.Lock()
	for _, cancel := range i.running {
		cancel()
	}
	i.mu.Unlock()
	i.ended.Wait()
}

// GetTrace returns an accepted trace.
func (i *Investigations) GetTrace(ctx context.Context, req app.TraceRequest) (app.TraceView, error) {
	return i.service.GetTrace(ctx, req)
}
