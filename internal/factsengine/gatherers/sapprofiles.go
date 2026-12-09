// SPDX-FileCopyrightText: SUSE LLC
// SPDX-License-Identifier: GPL-3.0-or-later

package gatherers

import (
	"context"
	"encoding/json"
	"log/slog"
	"path"
	"path/filepath"

	"github.com/spf13/afero"
	"github.com/trento-project/agent/v3/internal/core/sapsystem"
	"github.com/trento-project/agent/v3/pkg/factsengine/entities"
)

const (
	SapProfilesGathererName = "sap_profiles"
	sapInstallationPath     = "/usr/sap"

	sapProfilesFileSystemMsg = "error reading the sap profiles file system"
	sapProfilesDecodingMsg   = "error decoding sap profiles content"
)

//nolint:gochecknoglobals
var (
	SapProfilesFileSystemError = entities.FactGatheringError{
		Type:    "sap-profiles-file-system-error",
		Message: sapProfilesFileSystemMsg,
	}

	SapProfilesDecodingError = entities.FactGatheringError{
		Type:    "sap-profiles-decoding-error",
		Message: sapProfilesDecodingMsg,
	}
)

type SapProfile struct {
	Name    string            `json:"name"`
	Path    string            `json:"path"`
	Content map[string]string `json:"content"`
}

type SapSystemEntry struct {
	Profiles []SapProfile `json:"profiles"`
}

type SapSystemMap map[string]SapSystemEntry

type SapProfilesGatherer struct {
	fs afero.Fs
}

func NewDefaultSapProfilesGatherer() *SapProfilesGatherer {
	return NewSapProfilesGatherer(afero.NewOsFs())
}

func NewSapProfilesGatherer(fs afero.Fs) *SapProfilesGatherer {
	return &SapProfilesGatherer{fs: fs}
}

func (s *SapProfilesGatherer) Gather(
	ctx context.Context,
	factsRequests []entities.FactRequest,
) ([]entities.Fact, error) {
	slog.Info("Starting facts gathering process", "gatherer", SapProfilesGathererName)

	facts := []entities.Fact{}
	systems := make(SapSystemMap)

	systemPaths, err := sapsystem.FindSystems(s.fs, sapsystem.WithIgnoreDiagnosticsAgent())
	if err != nil {
		slog.Error("Error reading the sap profiles file system", "error", err)

		return nil, SapProfilesFileSystemError.Wrap(err.Error())
	}

	for _, systemPath := range systemPaths {
		sid := filepath.Base(systemPath)

		profiles, err := mapSapProfiles(s.fs, sid)
		if err != nil {
			slog.Error("Error reading the sap profiles file system", "error", err)

			return nil, SapProfilesFileSystemError.Wrap(err.Error())
		}

		systems[sid] = SapSystemEntry{
			Profiles: profiles,
		}
	}

	factValues, err := systemsToFactValue(systems)
	if err != nil {
		slog.Error("Error decoding sap profiles content", "error", err)

		return nil, SapProfilesDecodingError.Wrap(err.Error())
	}

	for _, requestedFact := range factsRequests {
		facts = append(facts, entities.NewFactGatheredWithRequest(requestedFact, factValues))
	}

	if ctx.Err() != nil {
		slog.Error("Context error", "error", ctx.Err().Error())

		return nil, ctx.Err()
	}

	slog.Info("Requested facts gathered", "gatherer", SapProfilesGathererName)

	return facts, nil
}

func mapSapProfiles(fs afero.Fs, sid string) ([]SapProfile, error) {
	profiles := []SapProfile{}

	profileNames, err := sapsystem.FindProfiles(fs, sid)
	if err != nil {
		return nil, err
	}

	for _, profileName := range profileNames {
		profilePath := path.Join(sapInstallationPath, sid, "SYS/profile", profileName)

		content, err := sapsystem.GetProfileData(fs, profilePath)
		if err != nil {
			return nil, err
		}

		profiles = append(profiles, SapProfile{Name: profileName, Path: profilePath, Content: content})
	}

	return profiles, nil
}

func systemsToFactValue(profiles SapSystemMap) (entities.FactValue, error) {
	marshalled, err := json.Marshal(&profiles)
	if err != nil {
		return nil, err
	}

	var unmarshalled map[string]any

	err = json.Unmarshal(marshalled, &unmarshalled)
	if err != nil {
		return nil, err
	}

	return entities.NewFactValue(unmarshalled, entities.WithStringConversion())
}
