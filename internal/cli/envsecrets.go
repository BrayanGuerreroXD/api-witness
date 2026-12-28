package cli

import (
	"context"
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// saveWithSecrets saves an environment and stores the secrets it refers to.
// When a secret cannot be stored the environment is left as it was before.
func saveWithSecrets(ctx context.Context, service app.Service, projectID string,
	environment app.EnvironmentView, secrets []app.SetSecretRequest,
) (app.EnvironmentView, error) {
	var none app.EnvironmentView
	existing, err := service.ListEnvironments(ctx, app.ProjectRequest{ProjectID: projectID})
	if err != nil {
		return none, err
	}
	saved, err := service.SaveEnvironment(ctx, app.SaveEnvironmentRequest{
		ProjectID: projectID, Environment: environment,
	})
	if err != nil {
		return none, err
	}
	for _, secret := range secrets {
		if err := service.SetSecret(ctx, secret); err != nil {
			// The environment is put back also when the command was cancelled.
			if undo := restore(context.WithoutCancel(ctx), service, projectID, saved.Name, existing); undo != nil {
				failure, _ := describe(err, true)
				failure.Hint += "; the environment " + saved.Name + " was saved and could not be undone"
				return none, failure
			}
			return none, err
		}
	}
	return saved, nil
}

// restore puts back the environment called name as existing has it, or removes
// it when it was not there.
func restore(ctx context.Context, service app.Service, projectID, name string, existing []app.EnvironmentView) error {
	i := slices.IndexFunc(existing, func(e app.EnvironmentView) bool { return e.Name == name })
	if i < 0 {
		return service.RemoveEnvironment(ctx, app.EnvironmentRequest{ProjectID: projectID, Name: name})
	}
	_, err := service.SaveEnvironment(ctx, app.SaveEnvironmentRequest{ProjectID: projectID, Environment: existing[i]})
	return err
}
