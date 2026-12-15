// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAnalyzerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzer(v *GetAnalyzerResponseBodyAnalyzer) *GetAnalyzerResponseBody
	GetAnalyzer() *GetAnalyzerResponseBodyAnalyzer
	SetRequestId(v string) *GetAnalyzerResponseBody
	GetRequestId() *string
}

type GetAnalyzerResponseBody struct {
	// The Analyzer information.
	Analyzer *GetAnalyzerResponseBodyAnalyzer `json:"Analyzer,omitempty" xml:"Analyzer,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 29DC0726-CDA5-5D68-9723-5F3A044CB8ED
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetAnalyzerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAnalyzerResponseBody) GoString() string {
	return s.String()
}

func (s *GetAnalyzerResponseBody) GetAnalyzer() *GetAnalyzerResponseBodyAnalyzer {
	return s.Analyzer
}

func (s *GetAnalyzerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAnalyzerResponseBody) SetAnalyzer(v *GetAnalyzerResponseBodyAnalyzer) *GetAnalyzerResponseBody {
	s.Analyzer = v
	return s
}

func (s *GetAnalyzerResponseBody) SetRequestId(v string) *GetAnalyzerResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAnalyzerResponseBody) Validate() error {
	if s.Analyzer != nil {
		if err := s.Analyzer.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAnalyzerResponseBodyAnalyzer struct {
	// The fault error message of the Analyzer.
	AnalyzerError *GetAnalyzerResponseBodyAnalyzerAnalyzerError `json:"AnalyzerError,omitempty" xml:"AnalyzerError,omitempty" type:"Struct"`
	// The ARN of the Analyzer.
	//
	// example:
	//
	// acs:accessanalyzer:cn-hangzhou:123456789012:analyzer/analyser1
	Arn *string `json:"Arn,omitempty" xml:"Arn,omitempty"`
	// The configuration of the Analyzer instance.
	Configuration *GetAnalyzerResponseBodyAnalyzerConfiguration `json:"Configuration,omitempty" xml:"Configuration,omitempty" type:"Struct"`
	// The creation time. The time is in ISO 8601 format in UTC.
	//
	// example:
	//
	// 2026-05-18T08:07:24Z
	CreatedTime *string `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The most recent resource analyzed by the Analyzer.
	LastAnalyzedResource *GetAnalyzerResponseBodyAnalyzerLastAnalyzedResource `json:"LastAnalyzedResource,omitempty" xml:"LastAnalyzedResource,omitempty" type:"Struct"`
	// The Analyzer name.
	//
	// example:
	//
	// analyzer1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The scan scope of the Analyzer. Valid values:
	//
	// - Account: account.
	//
	// - ResourceDirectory: resource directory.
	//
	// example:
	//
	// Account
	Scope *string `json:"Scope,omitempty" xml:"Scope,omitempty"`
	// The status of the Analyzer. Valid values:
	//
	// - Active: Running.
	//
	// - Creating: Being created.
	//
	// - Failed: Failed.
	//
	// - Disabled: Disabled.
	//
	// example:
	//
	// Active
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The type of the Analyzer. Valid values:
	//
	// - ExternalAccess: external access.
	//
	// - OverPrivileged: over-privileged.
	//
	// example:
	//
	// ExternalAccess
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetAnalyzerResponseBodyAnalyzer) String() string {
	return dara.Prettify(s)
}

func (s GetAnalyzerResponseBodyAnalyzer) GoString() string {
	return s.String()
}

func (s *GetAnalyzerResponseBodyAnalyzer) GetAnalyzerError() *GetAnalyzerResponseBodyAnalyzerAnalyzerError {
	return s.AnalyzerError
}

func (s *GetAnalyzerResponseBodyAnalyzer) GetArn() *string {
	return s.Arn
}

func (s *GetAnalyzerResponseBodyAnalyzer) GetConfiguration() *GetAnalyzerResponseBodyAnalyzerConfiguration {
	return s.Configuration
}

func (s *GetAnalyzerResponseBodyAnalyzer) GetCreatedTime() *string {
	return s.CreatedTime
}

func (s *GetAnalyzerResponseBodyAnalyzer) GetLastAnalyzedResource() *GetAnalyzerResponseBodyAnalyzerLastAnalyzedResource {
	return s.LastAnalyzedResource
}

func (s *GetAnalyzerResponseBodyAnalyzer) GetName() *string {
	return s.Name
}

func (s *GetAnalyzerResponseBodyAnalyzer) GetScope() *string {
	return s.Scope
}

func (s *GetAnalyzerResponseBodyAnalyzer) GetStatus() *string {
	return s.Status
}

func (s *GetAnalyzerResponseBodyAnalyzer) GetType() *string {
	return s.Type
}

func (s *GetAnalyzerResponseBodyAnalyzer) SetAnalyzerError(v *GetAnalyzerResponseBodyAnalyzerAnalyzerError) *GetAnalyzerResponseBodyAnalyzer {
	s.AnalyzerError = v
	return s
}

func (s *GetAnalyzerResponseBodyAnalyzer) SetArn(v string) *GetAnalyzerResponseBodyAnalyzer {
	s.Arn = &v
	return s
}

func (s *GetAnalyzerResponseBodyAnalyzer) SetConfiguration(v *GetAnalyzerResponseBodyAnalyzerConfiguration) *GetAnalyzerResponseBodyAnalyzer {
	s.Configuration = v
	return s
}

func (s *GetAnalyzerResponseBodyAnalyzer) SetCreatedTime(v string) *GetAnalyzerResponseBodyAnalyzer {
	s.CreatedTime = &v
	return s
}

func (s *GetAnalyzerResponseBodyAnalyzer) SetLastAnalyzedResource(v *GetAnalyzerResponseBodyAnalyzerLastAnalyzedResource) *GetAnalyzerResponseBodyAnalyzer {
	s.LastAnalyzedResource = v
	return s
}

func (s *GetAnalyzerResponseBodyAnalyzer) SetName(v string) *GetAnalyzerResponseBodyAnalyzer {
	s.Name = &v
	return s
}

func (s *GetAnalyzerResponseBodyAnalyzer) SetScope(v string) *GetAnalyzerResponseBodyAnalyzer {
	s.Scope = &v
	return s
}

func (s *GetAnalyzerResponseBodyAnalyzer) SetStatus(v string) *GetAnalyzerResponseBodyAnalyzer {
	s.Status = &v
	return s
}

func (s *GetAnalyzerResponseBodyAnalyzer) SetType(v string) *GetAnalyzerResponseBodyAnalyzer {
	s.Type = &v
	return s
}

func (s *GetAnalyzerResponseBodyAnalyzer) Validate() error {
	if s.AnalyzerError != nil {
		if err := s.AnalyzerError.Validate(); err != nil {
			return err
		}
	}
	if s.Configuration != nil {
		if err := s.Configuration.Validate(); err != nil {
			return err
		}
	}
	if s.LastAnalyzedResource != nil {
		if err := s.LastAnalyzedResource.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAnalyzerResponseBodyAnalyzerAnalyzerError struct {
	// The error code.
	//
	// example:
	//
	// DELEGATED_ADMINISTRATOR_DEREGISTERED
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The error message.
	//
	// example:
	//
	// Access denied
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
}

func (s GetAnalyzerResponseBodyAnalyzerAnalyzerError) String() string {
	return dara.Prettify(s)
}

func (s GetAnalyzerResponseBodyAnalyzerAnalyzerError) GoString() string {
	return s.String()
}

func (s *GetAnalyzerResponseBodyAnalyzerAnalyzerError) GetCode() *string {
	return s.Code
}

func (s *GetAnalyzerResponseBodyAnalyzerAnalyzerError) GetMessage() *string {
	return s.Message
}

func (s *GetAnalyzerResponseBodyAnalyzerAnalyzerError) SetCode(v string) *GetAnalyzerResponseBodyAnalyzerAnalyzerError {
	s.Code = &v
	return s
}

func (s *GetAnalyzerResponseBodyAnalyzerAnalyzerError) SetMessage(v string) *GetAnalyzerResponseBodyAnalyzerAnalyzerError {
	s.Message = &v
	return s
}

func (s *GetAnalyzerResponseBodyAnalyzerAnalyzerError) Validate() error {
	return dara.Validate(s)
}

type GetAnalyzerResponseBodyAnalyzerConfiguration struct {
	// The configuration for the OverPrivileged type.
	OverPrivilegedConfiguration *GetAnalyzerResponseBodyAnalyzerConfigurationOverPrivilegedConfiguration `json:"OverPrivilegedConfiguration,omitempty" xml:"OverPrivilegedConfiguration,omitempty" type:"Struct"`
}

func (s GetAnalyzerResponseBodyAnalyzerConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetAnalyzerResponseBodyAnalyzerConfiguration) GoString() string {
	return s.String()
}

func (s *GetAnalyzerResponseBodyAnalyzerConfiguration) GetOverPrivilegedConfiguration() *GetAnalyzerResponseBodyAnalyzerConfigurationOverPrivilegedConfiguration {
	return s.OverPrivilegedConfiguration
}

func (s *GetAnalyzerResponseBodyAnalyzerConfiguration) SetOverPrivilegedConfiguration(v *GetAnalyzerResponseBodyAnalyzerConfigurationOverPrivilegedConfiguration) *GetAnalyzerResponseBodyAnalyzerConfiguration {
	s.OverPrivilegedConfiguration = v
	return s
}

func (s *GetAnalyzerResponseBodyAnalyzerConfiguration) Validate() error {
	if s.OverPrivilegedConfiguration != nil {
		if err := s.OverPrivilegedConfiguration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAnalyzerResponseBodyAnalyzerConfigurationOverPrivilegedConfiguration struct {
	// The time period used to calculate unused access.
	//
	// example:
	//
	// 90
	UnusedAccessAge *int32 `json:"UnusedAccessAge,omitempty" xml:"UnusedAccessAge,omitempty"`
}

func (s GetAnalyzerResponseBodyAnalyzerConfigurationOverPrivilegedConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetAnalyzerResponseBodyAnalyzerConfigurationOverPrivilegedConfiguration) GoString() string {
	return s.String()
}

func (s *GetAnalyzerResponseBodyAnalyzerConfigurationOverPrivilegedConfiguration) GetUnusedAccessAge() *int32 {
	return s.UnusedAccessAge
}

func (s *GetAnalyzerResponseBodyAnalyzerConfigurationOverPrivilegedConfiguration) SetUnusedAccessAge(v int32) *GetAnalyzerResponseBodyAnalyzerConfigurationOverPrivilegedConfiguration {
	s.UnusedAccessAge = &v
	return s
}

func (s *GetAnalyzerResponseBodyAnalyzerConfigurationOverPrivilegedConfiguration) Validate() error {
	return dara.Validate(s)
}

type GetAnalyzerResponseBodyAnalyzerLastAnalyzedResource struct {
	// The time when the analysis was last run. The time is in ISO 8601 format in UTC.
	//
	// example:
	//
	// 2026-05-18T08:07:24Z
	AnalyzedTime *string `json:"AnalyzedTime,omitempty" xml:"AnalyzedTime,omitempty"`
	// The ARN of the most recent resource analyzed by the Analyzer.
	//
	// example:
	//
	// acs:ram::1944809621972557:role/testrole
	ResourceArn *string `json:"ResourceArn,omitempty" xml:"ResourceArn,omitempty"`
}

func (s GetAnalyzerResponseBodyAnalyzerLastAnalyzedResource) String() string {
	return dara.Prettify(s)
}

func (s GetAnalyzerResponseBodyAnalyzerLastAnalyzedResource) GoString() string {
	return s.String()
}

func (s *GetAnalyzerResponseBodyAnalyzerLastAnalyzedResource) GetAnalyzedTime() *string {
	return s.AnalyzedTime
}

func (s *GetAnalyzerResponseBodyAnalyzerLastAnalyzedResource) GetResourceArn() *string {
	return s.ResourceArn
}

func (s *GetAnalyzerResponseBodyAnalyzerLastAnalyzedResource) SetAnalyzedTime(v string) *GetAnalyzerResponseBodyAnalyzerLastAnalyzedResource {
	s.AnalyzedTime = &v
	return s
}

func (s *GetAnalyzerResponseBodyAnalyzerLastAnalyzedResource) SetResourceArn(v string) *GetAnalyzerResponseBodyAnalyzerLastAnalyzedResource {
	s.ResourceArn = &v
	return s
}

func (s *GetAnalyzerResponseBodyAnalyzerLastAnalyzedResource) Validate() error {
	return dara.Validate(s)
}
