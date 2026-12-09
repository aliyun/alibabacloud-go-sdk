// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteFirewallPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteFirewallPolicyResponseBody
	GetRequestId() *string
}

type DeleteFirewallPolicyResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 896D338C-E4F4-41EC-A154-D605E5DE****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteFirewallPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteFirewallPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteFirewallPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteFirewallPolicyResponseBody) SetRequestId(v string) *DeleteFirewallPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteFirewallPolicyResponseBody) Validate() error {
	return dara.Validate(s)
}
