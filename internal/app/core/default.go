package core

import "github.com/BrayanGuerreroXD/api-witness/internal/config"

// NewDefault returns the service over the data of the current user, as the
// shipped programs use it. APIWITNESS_HOME moves all of it under one folder.
// scenariosDir is the --scenarios-dir value, or empty.
func NewDefault(scenariosDir string) (*Service, error) {
	paths, err := config.DefaultPaths()
	if err != nil {
		return nil, invalid(err.Error(), "set APIWITNESS_HOME to a folder for ApiWitness")
	}
	return New(Options{Paths: paths, ScenariosDirFlag: scenariosDir})
}
