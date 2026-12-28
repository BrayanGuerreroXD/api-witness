package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/version"
)

func check(name, detail string, err error, fix string) app.DoctorCheck {
	if err != nil {
		return app.DoctorCheck{Name: name, Detail: err.Error(), NextFix: fix}
	}
	return app.DoctorCheck{Name: name, OK: true, Detail: detail}
}

// writable creates and removes a file in the folder.
func writable(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	probe, err := os.CreateTemp(dir, "doctor-*.tmp")
	if err != nil {
		return err
	}
	return errors.Join(probe.Close(), os.Remove(probe.Name()))
}

// Doctor checks the paths, the configuration and, for a project, its folder,
// database and scenario folder. ProjectID may be empty.
func (s *Service) Doctor(ctx context.Context, req app.ProjectRequest) (app.DoctorReport, error) {
	report := app.DoctorReport{Version: version.Version}
	if err := ctx.Err(); err != nil {
		return report, wrap(err)
	}
	add := func(c app.DoctorCheck) { report.Checks = append(report.Checks, c) }
	_, configErr := s.config()
	add(check("configuration", s.opts.Paths.ConfigFile, configErr, "correct the configuration file"))
	add(check("data folder", s.opts.Paths.DataDir, writable(s.opts.Paths.DataDir), "allow writing to the folder"))
	if req.ProjectID == "" || configErr != nil {
		return report, nil
	}
	p, err := s.project(req.ProjectID)
	if err != nil {
		return report, err
	}
	_, rootErr := os.Stat(p.cfg.Root)
	add(check("project folder", p.cfg.Root, rootErr, "analyse the project in its new folder"))
	path, err := s.opts.Paths.ProjectDatabase(p.id)
	if err == nil {
		_, err = s.db(ctx, p.id)
	}
	add(check("database", path, err, "update ApiWitness, or delete the project and analyse it again"))
	folder, err := s.folder(p)
	add(check("scenario folder", folder.Dir+" (chosen by "+folder.Source+")", err, "choose another scenario folder"))
	exports, _ := s.exportsDir(p)
	_, err = os.Stat(filepath.Dir(exports))
	if errors.Is(err, os.ErrNotExist) {
		err = nil // it is created by the first export
	}
	add(check("export folder", exports, err, "choose another export folder"))
	return report, nil
}
