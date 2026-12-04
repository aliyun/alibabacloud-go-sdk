// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iApplyHealthCheckTemplateToServerGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *ApplyHealthCheckTemplateToServerGroupRequest
	GetClientToken() *string
	SetDryRun(v bool) *ApplyHealthCheckTemplateToServerGroupRequest
	GetDryRun() *bool
	SetHealthCheckTemplateId(v string) *ApplyHealthCheckTemplateToServerGroupRequest
	GetHealthCheckTemplateId() *string
	SetServerGroupId(v string) *ApplyHealthCheckTemplateToServerGroupRequest
	GetServerGroupId() *string
}

type ApplyHealthCheckTemplateToServerGroupRequest struct {
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can generate the value of this parameter on the client side. Make sure that the value is unique across different requests and can be up to 64 ASCII characters in length.
	//
	// > If you do not specify this parameter, the system automatically uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- of each API request may be different.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-42665******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to only precheck the request. Valid values:
	//
	// - **true**: Prechecks the request without creating the resource. The system checks whether required parameters are specified, the request format is valid, and the service limits are met. If the request fails the precheck, the corresponding error is returned. If the request passes the precheck, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): Sends a normal request. If the request passes the precheck, an HTTP 2xx status code is returned and the operation is performed.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the health check template.
	//
	// This parameter is required.
	//
	// example:
	//
	// hct-bp1qjwo61pqz3ahltv****
	HealthCheckTemplateId *string `json:"HealthCheckTemplateId,omitempty" xml:"HealthCheckTemplateId,omitempty"`
	// The ID of the backend server group.
	//
	// This parameter is required.
	//
	// example:
	//
	// sgp-n80wyad08u0tox****
	ServerGroupId *string `json:"ServerGroupId,omitempty" xml:"ServerGroupId,omitempty"`
}

func (s ApplyHealthCheckTemplateToServerGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s ApplyHealthCheckTemplateToServerGroupRequest) GoString() string {
	return s.String()
}

func (s *ApplyHealthCheckTemplateToServerGroupRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ApplyHealthCheckTemplateToServerGroupRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ApplyHealthCheckTemplateToServerGroupRequest) GetHealthCheckTemplateId() *string {
	return s.HealthCheckTemplateId
}

func (s *ApplyHealthCheckTemplateToServerGroupRequest) GetServerGroupId() *string {
	return s.ServerGroupId
}

func (s *ApplyHealthCheckTemplateToServerGroupRequest) SetClientToken(v string) *ApplyHealthCheckTemplateToServerGroupRequest {
	s.ClientToken = &v
	return s
}

func (s *ApplyHealthCheckTemplateToServerGroupRequest) SetDryRun(v bool) *ApplyHealthCheckTemplateToServerGroupRequest {
	s.DryRun = &v
	return s
}

func (s *ApplyHealthCheckTemplateToServerGroupRequest) SetHealthCheckTemplateId(v string) *ApplyHealthCheckTemplateToServerGroupRequest {
	s.HealthCheckTemplateId = &v
	return s
}

func (s *ApplyHealthCheckTemplateToServerGroupRequest) SetServerGroupId(v string) *ApplyHealthCheckTemplateToServerGroupRequest {
	s.ServerGroupId = &v
	return s
}

func (s *ApplyHealthCheckTemplateToServerGroupRequest) Validate() error {
	return dara.Validate(s)
}
