// SPDX-FileCopyrightText: SUSE LLC
// SPDX-License-Identifier: GPL-3.0-or-later

package gatherers_test

import (
	"context"
	"errors"
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/suite"
	"github.com/trento-project/agent/v3/internal/factsengine/gatherers"
	"github.com/trento-project/agent/v3/internal/factsengine/gatherers/mocks"
	"github.com/trento-project/agent/v3/pkg/factsengine/entities"
)

type SapInstanceHostnameResolverTestSuite struct {
	suite.Suite

	mockResolver *mocks.MockHostnameResolver
	mockPinger   *mocks.MockHostPinger
}

func TestSapInstanceHostnameResolverTestSuite(t *testing.T) {
	suite.Run(t, new(SapInstanceHostnameResolverTestSuite))
}

func (suite *SapInstanceHostnameResolverTestSuite) SetupTest() {
	suite.mockResolver = new(mocks.MockHostnameResolver)
	suite.mockPinger = new(mocks.MockHostPinger)
}

func (suite *SapInstanceHostnameResolverTestSuite) TestSapInstanceHostnameResolverSuccess() {
	appFS := afero.NewMemMapFs()

	err := appFS.MkdirAll("/usr/sap/QAS", 0o644)
	suite.Require().NoError(err)
	err = appFS.MkdirAll("/usr/sap/NWP", 0o644)
	suite.Require().NoError(err)

	err = afero.WriteFile(appFS, "/usr/sap/QAS/SYS/profile/QAS_ASCS00_sapqasas", []byte{}, 0o644)
	suite.Require().NoError(err)
	err = afero.WriteFile(appFS, "/usr/sap/QAS/SYS/profile/QAS_ERS10_sapqaser", []byte{}, 0o644)
	suite.Require().NoError(err)
	err = afero.WriteFile(appFS, "/usr/sap/NWP/SYS/profile/NWP_ERS10_sapnwper", []byte{}, 0o644)
	suite.Require().NoError(err)

	suite.mockResolver.On("LookupHost", "sapqasas").Return([]string{"10.1.1.5"}, nil)
	suite.mockPinger.On("Ping", "sapqasas").Return(true, nil)
	suite.mockResolver.On("LookupHost", "sapqaser").Return([]string{"10.1.1.6"}, nil)
	suite.mockPinger.On("Ping", "sapqaser").Return(true, nil)
	suite.mockResolver.On("LookupHost", "sapnwper").Return([]string{"10.1.1.7"}, nil)
	suite.mockPinger.On("Ping", "sapnwper").Return(false, nil)

	g := gatherers.NewSapInstanceHostnameResolverGatherer(appFS, suite.mockResolver, suite.mockPinger)

	factRequests := []entities.FactRequest{{
		Name:     "sapinstance_hostname_resolver",
		Gatherer: "sapinstance_hostname_resolver",
		CheckID:  "check1",
	}}

	factResults, err := g.Gather(context.Background(), factRequests)

	expectedResults := []entities.Fact{
		{
			Name:    "sapinstance_hostname_resolver",
			CheckID: "check1",
			Value: &entities.FactValueMap{
				Value: map[string]entities.FactValue{
					"QAS": &entities.FactValueList{
						Value: []entities.FactValue{
							&entities.FactValueMap{
								Value: map[string]entities.FactValue{
									"hostname": &entities.FactValueString{Value: "sapqasas"},
									"addresses": &entities.FactValueList{
										Value: []entities.FactValue{
											&entities.FactValueString{Value: "10.1.1.5"},
										},
									},
									"instance_name": &entities.FactValueString{Value: "ASCS00"},
									"reachability":  &entities.FactValueBool{Value: true},
								},
							},
							&entities.FactValueMap{
								Value: map[string]entities.FactValue{
									"hostname": &entities.FactValueString{Value: "sapqaser"},
									"addresses": &entities.FactValueList{
										Value: []entities.FactValue{
											&entities.FactValueString{Value: "10.1.1.6"},
										},
									},
									"instance_name": &entities.FactValueString{Value: "ERS10"},
									"reachability":  &entities.FactValueBool{Value: true},
								},
							},
						},
					},
					"NWP": &entities.FactValueList{
						Value: []entities.FactValue{
							&entities.FactValueMap{
								Value: map[string]entities.FactValue{
									"hostname": &entities.FactValueString{Value: "sapnwper"},
									"addresses": &entities.FactValueList{
										Value: []entities.FactValue{
											&entities.FactValueString{Value: "10.1.1.7"},
										},
									},
									"instance_name": &entities.FactValueString{Value: "ERS10"},
									"reachability":  &entities.FactValueBool{Value: false},
								},
							},
						},
					},
				},
			},
		},
	}

	suite.Require().NoError(err)
	suite.Equal(expectedResults, factResults)
}

func (suite *SapInstanceHostnameResolverTestSuite) TestSapInstanceHostnameResolverNoProfiles() {
	appFS := afero.NewMemMapFs()

	err := appFS.MkdirAll("/usr/sap/QAS", 0o644)
	suite.Require().NoError(err)

	g := gatherers.NewSapInstanceHostnameResolverGatherer(appFS, suite.mockResolver, suite.mockPinger)

	factRequests := []entities.FactRequest{{
		Name:     "sapinstance_hostname_resolver",
		Gatherer: "sapinstance_hostname_resolver",
		CheckID:  "check1",
	}}

	factResults, err := g.Gather(context.Background(), factRequests)
	suite.Nil(factResults)
	suite.Require().
		EqualError(err, "fact gathering error: sapinstance-hostname-resolver-details-error - error gathering details: open /usr/sap/QAS/SYS/profile: file does not exist")
}

func (suite *SapInstanceHostnameResolverTestSuite) TestSapInstanceHostnameResolverSkipsDiagnosticsAgent() {
	appFS := afero.NewMemMapFs()

	// Simulate the presence of the Diagnostics Agent
	err := appFS.MkdirAll("/usr/sap/DAA/SMDA98", 0o644)
	suite.Require().NoError(err)
	err = appFS.MkdirAll("/usr/sap/QAS", 0o644)
	suite.Require().NoError(err)

	err = afero.WriteFile(appFS, "/usr/sap/QAS/SYS/profile/QAS_ASCS00_sapqasas", []byte{}, 0o644)
	suite.Require().NoError(err)

	suite.mockResolver.On("LookupHost", "sapqasas").Return([]string{"10.1.1.5"}, nil)
	suite.mockPinger.On("Ping", "sapqasas").Return(true, nil)

	g := gatherers.NewSapInstanceHostnameResolverGatherer(appFS, suite.mockResolver, suite.mockPinger)

	factRequests := []entities.FactRequest{{
		Name:     "sapinstance_hostname_resolver",
		Gatherer: "sapinstance_hostname_resolver",
		CheckID:  "check1",
	}}

	expectedResults := []entities.Fact{
		{
			Name:    "sapinstance_hostname_resolver",
			CheckID: "check1",
			Value: &entities.FactValueMap{
				Value: map[string]entities.FactValue{
					"QAS": &entities.FactValueList{
						Value: []entities.FactValue{
							&entities.FactValueMap{
								Value: map[string]entities.FactValue{
									"hostname": &entities.FactValueString{Value: "sapqasas"},
									"addresses": &entities.FactValueList{
										Value: []entities.FactValue{
											&entities.FactValueString{Value: "10.1.1.5"},
										},
									},
									"instance_name": &entities.FactValueString{Value: "ASCS00"},
									"reachability":  &entities.FactValueBool{Value: true},
								},
							},
						},
					},
				},
			},
		},
	}

	factResults, err := g.Gather(context.Background(), factRequests)
	suite.Require().NoError(err)
	suite.Equal(expectedResults, factResults)
}

func (suite *SapInstanceHostnameResolverTestSuite) TestSapInstanceHostnameResolverLookupHostError() {
	appFS := afero.NewMemMapFs()

	err := appFS.MkdirAll("/usr/sap/QAS", 0o644)
	suite.Require().NoError(err)

	err = afero.WriteFile(appFS, "/usr/sap/QAS/SYS/profile/QAS_ASCS00_sapqasas", []byte{}, 0o644)
	suite.Require().NoError(err)

	suite.mockResolver.On("LookupHost", "sapqasas").
		Return([]string{}, errors.New("lookup sapqasas on 169.254.169.254:53: dial udp 169.254.169.254:53: connect: no route to host"))
	suite.mockPinger.On("Ping", "sapqasas").Return(false, nil)

	g := gatherers.NewSapInstanceHostnameResolverGatherer(appFS, suite.mockResolver, suite.mockPinger)

	factRequests := []entities.FactRequest{{
		Name:     "sapinstance_hostname_resolver",
		Gatherer: "sapinstance_hostname_resolver",
		CheckID:  "check1",
	}}

	expectedResults := []entities.Fact{
		{
			Name:    "sapinstance_hostname_resolver",
			CheckID: "check1",
			Value: &entities.FactValueMap{
				Value: map[string]entities.FactValue{
					"QAS": &entities.FactValueList{
						Value: []entities.FactValue{
							&entities.FactValueMap{
								Value: map[string]entities.FactValue{
									"hostname": &entities.FactValueString{Value: "sapqasas"},
									"addresses": &entities.FactValueList{
										Value: []entities.FactValue{},
									},
									"instance_name": &entities.FactValueString{Value: "ASCS00"},
									"reachability":  &entities.FactValueBool{Value: false},
								},
							},
						},
					},
				},
			},
		},
	}

	factResults, err := g.Gather(context.Background(), factRequests)

	suite.Require().NoError(err)
	suite.Equal(expectedResults, factResults)
}

func (suite *SapInstanceHostnameResolverTestSuite) TestSapInstanceHostnameResolverContextCancelled() {
	appFS := afero.NewMemMapFs()
	gatherer := gatherers.NewSapInstanceHostnameResolverGatherer(appFS, suite.mockResolver, suite.mockPinger)

	factsRequest := []entities.FactRequest{{
		Name:     "sapinstance_hostname_resolver",
		Gatherer: "sapinstance_hostname_resolver",
		CheckID:  "check1",
	}}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	factResults, err := gatherer.Gather(ctx, factsRequest)

	suite.Require().Error(err)
	suite.Empty(factResults)
}
