// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableDeletionProtectionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *DisableDeletionProtectionRequest
	GetClientToken() *string
	SetDryRun(v bool) *DisableDeletionProtectionRequest
	GetDryRun() *bool
	SetResourceId(v string) *DisableDeletionProtectionRequest
	GetResourceId() *string
}

type DisableDeletionProtectionRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can generate the value on the client side and ensure that the value is unique across different requests. The client token supports only ASCII characters and can be up to 64 characters in length.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B3FF3898
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run. Valid values:
	//
	// - **true**: performs a dry run without creating resources. The system checks whether required parameters are specified, the request format is valid, and service limits are met. If the request fails the dry run, an error is returned. If the request passes the dry run, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): sends a normal request. If the request passes the dry run, an `HTTP_2xx` status code is returned and the operation is performed.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The resource ID, which is the ALB instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// alb-o9ulmq5hgn68jk****
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
}

func (s DisableDeletionProtectionRequest) String() string {
	return dara.Prettify(s)
}

func (s DisableDeletionProtectionRequest) GoString() string {
	return s.String()
}

func (s *DisableDeletionProtectionRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *DisableDeletionProtectionRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *DisableDeletionProtectionRequest) GetResourceId() *string {
	return s.ResourceId
}

func (s *DisableDeletionProtectionRequest) SetClientToken(v string) *DisableDeletionProtectionRequest {
	s.ClientToken = &v
	return s
}

func (s *DisableDeletionProtectionRequest) SetDryRun(v bool) *DisableDeletionProtectionRequest {
	s.DryRun = &v
	return s
}

func (s *DisableDeletionProtectionRequest) SetResourceId(v string) *DisableDeletionProtectionRequest {
	s.ResourceId = &v
	return s
}

func (s *DisableDeletionProtectionRequest) Validate() error {
	return dara.Validate(s)
}
