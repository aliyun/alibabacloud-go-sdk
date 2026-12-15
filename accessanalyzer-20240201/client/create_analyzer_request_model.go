// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAnalyzerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzerName(v string) *CreateAnalyzerRequest
	GetAnalyzerName() *string
	SetConfiguration(v *CreateAnalyzerRequestConfiguration) *CreateAnalyzerRequest
	GetConfiguration() *CreateAnalyzerRequestConfiguration
	SetScope(v string) *CreateAnalyzerRequest
	GetScope() *string
	SetType(v string) *CreateAnalyzerRequest
	GetType() *string
}

type CreateAnalyzerRequest struct {
	// The name of the Analyzer.
	//
	// This parameter is required.
	//
	// example:
	//
	// MyAnalyzer
	AnalyzerName *string `json:"AnalyzerName,omitempty" xml:"AnalyzerName,omitempty"`
	// The configuration information of the Analyzer instance.
	Configuration *CreateAnalyzerRequestConfiguration `json:"Configuration,omitempty" xml:"Configuration,omitempty" type:"Struct"`
	// The scan scope of the Analyzer. Valid values:
	//
	// - Account: account
	//
	// - ResourceDirectory: resource directory
	//
	// example:
	//
	// Account
	Scope *string `json:"Scope,omitempty" xml:"Scope,omitempty"`
	// The type of the Analyzer. Valid values:
	//
	// - ExternalAccess: external access
	//
	// - OverPrivileged: over-privileged access
	//
	// example:
	//
	// ExternalAccess
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s CreateAnalyzerRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAnalyzerRequest) GoString() string {
	return s.String()
}

func (s *CreateAnalyzerRequest) GetAnalyzerName() *string {
	return s.AnalyzerName
}

func (s *CreateAnalyzerRequest) GetConfiguration() *CreateAnalyzerRequestConfiguration {
	return s.Configuration
}

func (s *CreateAnalyzerRequest) GetScope() *string {
	return s.Scope
}

func (s *CreateAnalyzerRequest) GetType() *string {
	return s.Type
}

func (s *CreateAnalyzerRequest) SetAnalyzerName(v string) *CreateAnalyzerRequest {
	s.AnalyzerName = &v
	return s
}

func (s *CreateAnalyzerRequest) SetConfiguration(v *CreateAnalyzerRequestConfiguration) *CreateAnalyzerRequest {
	s.Configuration = v
	return s
}

func (s *CreateAnalyzerRequest) SetScope(v string) *CreateAnalyzerRequest {
	s.Scope = &v
	return s
}

func (s *CreateAnalyzerRequest) SetType(v string) *CreateAnalyzerRequest {
	s.Type = &v
	return s
}

func (s *CreateAnalyzerRequest) Validate() error {
	if s.Configuration != nil {
		if err := s.Configuration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAnalyzerRequestConfiguration struct {
	// The configuration information for the OverPrivileged type.
	OverPrivilegedConfiguration *CreateAnalyzerRequestConfigurationOverPrivilegedConfiguration `json:"OverPrivilegedConfiguration,omitempty" xml:"OverPrivilegedConfiguration,omitempty" type:"Struct"`
}

func (s CreateAnalyzerRequestConfiguration) String() string {
	return dara.Prettify(s)
}

func (s CreateAnalyzerRequestConfiguration) GoString() string {
	return s.String()
}

func (s *CreateAnalyzerRequestConfiguration) GetOverPrivilegedConfiguration() *CreateAnalyzerRequestConfigurationOverPrivilegedConfiguration {
	return s.OverPrivilegedConfiguration
}

func (s *CreateAnalyzerRequestConfiguration) SetOverPrivilegedConfiguration(v *CreateAnalyzerRequestConfigurationOverPrivilegedConfiguration) *CreateAnalyzerRequestConfiguration {
	s.OverPrivilegedConfiguration = v
	return s
}

func (s *CreateAnalyzerRequestConfiguration) Validate() error {
	if s.OverPrivilegedConfiguration != nil {
		if err := s.OverPrivilegedConfiguration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAnalyzerRequestConfigurationOverPrivilegedConfiguration struct {
	// The dormant storage period. Default value: 90 days. Valid values: 1 to 365 days.
	//
	// example:
	//
	// 90
	UnusedAccessAge *int32 `json:"UnusedAccessAge,omitempty" xml:"UnusedAccessAge,omitempty"`
}

func (s CreateAnalyzerRequestConfigurationOverPrivilegedConfiguration) String() string {
	return dara.Prettify(s)
}

func (s CreateAnalyzerRequestConfigurationOverPrivilegedConfiguration) GoString() string {
	return s.String()
}

func (s *CreateAnalyzerRequestConfigurationOverPrivilegedConfiguration) GetUnusedAccessAge() *int32 {
	return s.UnusedAccessAge
}

func (s *CreateAnalyzerRequestConfigurationOverPrivilegedConfiguration) SetUnusedAccessAge(v int32) *CreateAnalyzerRequestConfigurationOverPrivilegedConfiguration {
	s.UnusedAccessAge = &v
	return s
}

func (s *CreateAnalyzerRequestConfigurationOverPrivilegedConfiguration) Validate() error {
	return dara.Validate(s)
}
