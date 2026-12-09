// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateFirewallPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateFirewallPolicyResponseBody
	GetRequestId() *string
}

type UpdateFirewallPolicyResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 896D338C-E4F4-41EC-A154-D605E5DE****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateFirewallPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateFirewallPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateFirewallPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateFirewallPolicyResponseBody) SetRequestId(v string) *UpdateFirewallPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateFirewallPolicyResponseBody) Validate() error {
	return dara.Validate(s)
}
