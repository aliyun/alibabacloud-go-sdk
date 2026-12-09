// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFirewallPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetFirewallPolicyId(v string) *CreateFirewallPolicyResponseBody
	GetFirewallPolicyId() *string
	SetRequestId(v string) *CreateFirewallPolicyResponseBody
	GetRequestId() *string
}

type CreateFirewallPolicyResponseBody struct {
	// The ID of the firewall policy.
	//
	// example:
	//
	// fw-xxx
	FirewallPolicyId *string `json:"FirewallPolicyId,omitempty" xml:"FirewallPolicyId,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 04F0F334-1335-436C-A1D7-6C044FE7****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateFirewallPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateFirewallPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *CreateFirewallPolicyResponseBody) GetFirewallPolicyId() *string {
	return s.FirewallPolicyId
}

func (s *CreateFirewallPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateFirewallPolicyResponseBody) SetFirewallPolicyId(v string) *CreateFirewallPolicyResponseBody {
	s.FirewallPolicyId = &v
	return s
}

func (s *CreateFirewallPolicyResponseBody) SetRequestId(v string) *CreateFirewallPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateFirewallPolicyResponseBody) Validate() error {
	return dara.Validate(s)
}
