// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteTransitRouterPolicyTableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *DeleteTransitRouterPolicyTableRequest
	GetClientToken() *string
	SetDryRun(v bool) *DeleteTransitRouterPolicyTableRequest
	GetDryRun() *bool
	SetPolicyTableId(v string) *DeleteTransitRouterPolicyTableRequest
	GetPolicyTableId() *string
}

type DeleteTransitRouterPolicyTableRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the value, but you must ensure that it is unique among different requests. The client token can contain only ASCII characters.
	//
	// > If you do not specify this parameter, the system uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- may vary with each API request.
	//
	// example:
	//
	// 02fb3da4****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run on the request. A dry run checks whether the required parameters are specified and validates the request format, permissions, and instance status. Valid values:
	//
	// - **false*	- (default): sends a normal request. If the request passes the dry run, the policy route table is deleted.
	//
	// - **true**: sends a dry run request. If the request passes the dry run, the system returns the ID of the request and the policy route table is not deleted. If the request fails the dry run, the system returns an error message.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The instance ID of the policy routing table.
	//
	// This parameter is required.
	//
	// example:
	//
	// ptbl-abc123xyz
	PolicyTableId *string `json:"PolicyTableId,omitempty" xml:"PolicyTableId,omitempty"`
}

func (s DeleteTransitRouterPolicyTableRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteTransitRouterPolicyTableRequest) GoString() string {
	return s.String()
}

func (s *DeleteTransitRouterPolicyTableRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *DeleteTransitRouterPolicyTableRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *DeleteTransitRouterPolicyTableRequest) GetPolicyTableId() *string {
	return s.PolicyTableId
}

func (s *DeleteTransitRouterPolicyTableRequest) SetClientToken(v string) *DeleteTransitRouterPolicyTableRequest {
	s.ClientToken = &v
	return s
}

func (s *DeleteTransitRouterPolicyTableRequest) SetDryRun(v bool) *DeleteTransitRouterPolicyTableRequest {
	s.DryRun = &v
	return s
}

func (s *DeleteTransitRouterPolicyTableRequest) SetPolicyTableId(v string) *DeleteTransitRouterPolicyTableRequest {
	s.PolicyTableId = &v
	return s
}

func (s *DeleteTransitRouterPolicyTableRequest) Validate() error {
	return dara.Validate(s)
}
