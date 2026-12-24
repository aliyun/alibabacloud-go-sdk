// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAddressIpVersionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddressIpVersion(v string) *UpdateAddressIpVersionRequest
	GetAddressIpVersion() *string
	SetClientToken(v string) *UpdateAddressIpVersionRequest
	GetClientToken() *string
	SetDryRun(v string) *UpdateAddressIpVersionRequest
	GetDryRun() *string
	SetLoadBalancerId(v string) *UpdateAddressIpVersionRequest
	GetLoadBalancerId() *string
}

type UpdateAddressIpVersionRequest struct {
	// The target IP address version. A value of `Ipv4` indicates IPv4 single-stack. A value of `DualStack` indicates IPv4 and IPv6 dual-stack.
	//
	// This parameter is required.
	//
	// example:
	//
	// DualStack
	AddressIpVersion *string `json:"AddressIpVersion,omitempty" xml:"AddressIpVersion,omitempty"`
	// The client token that is used to ensure the idempotence of the request. You can use the same value when you retry the same request. The token must be 1 to 64 characters in length and can contain only letters, digits, and hyphens (`-`).
	//
	// example:
	//
	// ettsdgfsdgdfg
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run. A value of `true` indicates that only the request parameters and business conditions are verified. If the verification passes, `DryRunOperation` is returned. If the verification fails, a corresponding error is returned. In both cases, the instance is not changed. A value of `false` is the default value, which indicates that the change is submitted after the verification passes.
	//
	// example:
	//
	// true
	DryRun *string `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the ALB instance to be changed.
	//
	// This parameter is required.
	//
	// example:
	//
	// alb-bp1b6c6b******
	LoadBalancerId *string `json:"LoadBalancerId,omitempty" xml:"LoadBalancerId,omitempty"`
}

func (s UpdateAddressIpVersionRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAddressIpVersionRequest) GoString() string {
	return s.String()
}

func (s *UpdateAddressIpVersionRequest) GetAddressIpVersion() *string {
	return s.AddressIpVersion
}

func (s *UpdateAddressIpVersionRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateAddressIpVersionRequest) GetDryRun() *string {
	return s.DryRun
}

func (s *UpdateAddressIpVersionRequest) GetLoadBalancerId() *string {
	return s.LoadBalancerId
}

func (s *UpdateAddressIpVersionRequest) SetAddressIpVersion(v string) *UpdateAddressIpVersionRequest {
	s.AddressIpVersion = &v
	return s
}

func (s *UpdateAddressIpVersionRequest) SetClientToken(v string) *UpdateAddressIpVersionRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateAddressIpVersionRequest) SetDryRun(v string) *UpdateAddressIpVersionRequest {
	s.DryRun = &v
	return s
}

func (s *UpdateAddressIpVersionRequest) SetLoadBalancerId(v string) *UpdateAddressIpVersionRequest {
	s.LoadBalancerId = &v
	return s
}

func (s *UpdateAddressIpVersionRequest) Validate() error {
	return dara.Validate(s)
}
