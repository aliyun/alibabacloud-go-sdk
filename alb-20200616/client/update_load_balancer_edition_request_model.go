// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateLoadBalancerEditionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *UpdateLoadBalancerEditionRequest
	GetClientToken() *string
	SetDryRun(v bool) *UpdateLoadBalancerEditionRequest
	GetDryRun() *bool
	SetLoadBalancerEdition(v string) *UpdateLoadBalancerEditionRequest
	GetLoadBalancerEdition() *string
	SetLoadBalancerId(v string) *UpdateLoadBalancerEditionRequest
	GetLoadBalancerId() *string
}

type UpdateLoadBalancerEditionRequest struct {
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can generate the value from your client and make sure that the value is unique across different requests. ClientToken supports only ASCII characters.
	//
	// > If you do not specify this parameter, the system automatically uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- of each API request may be different.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B3FF3898
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run on the request. Valid values:
	//
	// - **true**: performs a dry run and does not modify the application load balancing edition. The system checks whether the required parameters are specified, the request format is valid, and the service limits are met. If the request fails the dry run, the system returns an error. If the request passes the dry run, the system returns the `DryRunOperation` error code.
	//
	// - **false*	- (default): sends a normal request. If the request passes the dry run, the system returns an `HTTP_2xx` status code and modifies the edition.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The edition of the application load balancing. Different editions have different feature limits and billing policy.
	//
	// - **Basic**: Basic Edition.
	//
	// - **Standard**: Standard Edition.
	//
	// - **StandardWithWaf**: WAF-enhanced Edition.
	//
	// This parameter is required.
	//
	// example:
	//
	// Standard
	LoadBalancerEdition *string `json:"LoadBalancerEdition,omitempty" xml:"LoadBalancerEdition,omitempty"`
	// The application load balancing instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// alb-bp1b6c719dfa08ex****
	LoadBalancerId *string `json:"LoadBalancerId,omitempty" xml:"LoadBalancerId,omitempty"`
}

func (s UpdateLoadBalancerEditionRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateLoadBalancerEditionRequest) GoString() string {
	return s.String()
}

func (s *UpdateLoadBalancerEditionRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateLoadBalancerEditionRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *UpdateLoadBalancerEditionRequest) GetLoadBalancerEdition() *string {
	return s.LoadBalancerEdition
}

func (s *UpdateLoadBalancerEditionRequest) GetLoadBalancerId() *string {
	return s.LoadBalancerId
}

func (s *UpdateLoadBalancerEditionRequest) SetClientToken(v string) *UpdateLoadBalancerEditionRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateLoadBalancerEditionRequest) SetDryRun(v bool) *UpdateLoadBalancerEditionRequest {
	s.DryRun = &v
	return s
}

func (s *UpdateLoadBalancerEditionRequest) SetLoadBalancerEdition(v string) *UpdateLoadBalancerEditionRequest {
	s.LoadBalancerEdition = &v
	return s
}

func (s *UpdateLoadBalancerEditionRequest) SetLoadBalancerId(v string) *UpdateLoadBalancerEditionRequest {
	s.LoadBalancerId = &v
	return s
}

func (s *UpdateLoadBalancerEditionRequest) Validate() error {
	return dara.Validate(s)
}
