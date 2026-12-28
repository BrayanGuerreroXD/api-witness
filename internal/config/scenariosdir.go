package config

// EnvScenariosDir names the variable that selects the scenario folder.
const EnvScenariosDir = "APIWITNESS_SCENARIOS_DIR"

// Rules that can select the scenario folder, in order of precedence.
const (
	SourceFlag    = "flag"
	SourceEnv     = "env"
	SourceProject = "project"
	SourceDefault = "default"
)

// ResolveScenariosDir returns the first non-empty folder among the command line
// flag, the environment variable, the project setting and the default, with the
// rule that selected it (SC-6, SC-10).
func ResolveScenariosDir(flag, env, project, def string) (dir string, source string) {
	switch {
	case flag != "":
		return flag, SourceFlag
	case env != "":
		return env, SourceEnv
	case project != "":
		return project, SourceProject
	default:
		return def, SourceDefault
	}
}
