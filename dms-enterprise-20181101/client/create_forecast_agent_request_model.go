// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateForecastAgentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDataRegion(v string) *CreateForecastAgentRequest
	GetDataRegion() *string
	SetDryRun(v bool) *CreateForecastAgentRequest
	GetDryRun() *bool
}

type CreateForecastAgentRequest struct {
	// The region where the data lake resides.
	//
	// example:
	//
	// cn-hangzhou
	DataRegion *string `json:"DataRegion,omitempty" xml:"DataRegion,omitempty"`
	// Specifies whether to enable the DryRun mode. Valid values:
	//
	// - true: enables the DryRun mode.
	//
	// - false (default): disables the DryRun mode.
	//
	// The DryRun mode is used to test API calls and verify whether you have the required permissions on the corresponding resources and whether the request parameters are correctly configured. When the DryRun mode is enabled, KMS always returns a failure and the failure reason. The failure reasons include the following:
	//
	// - DryRunOperationError: The request would succeed if the DryRun parameter is not specified.
	//
	// - ValidationError: The parameters specified in the request are invalid.
	//
	// - AccessDeniedError: You are not authorized to perform this operation on the KMS resource.
	//
	// example:
	//
	// True
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
}

func (s CreateForecastAgentRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateForecastAgentRequest) GoString() string {
	return s.String()
}

func (s *CreateForecastAgentRequest) GetDataRegion() *string {
	return s.DataRegion
}

func (s *CreateForecastAgentRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateForecastAgentRequest) SetDataRegion(v string) *CreateForecastAgentRequest {
	s.DataRegion = &v
	return s
}

func (s *CreateForecastAgentRequest) SetDryRun(v bool) *CreateForecastAgentRequest {
	s.DryRun = &v
	return s
}

func (s *CreateForecastAgentRequest) Validate() error {
	return dara.Validate(s)
}
