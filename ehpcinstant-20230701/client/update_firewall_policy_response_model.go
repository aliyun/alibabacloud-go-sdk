// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateFirewallPolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateFirewallPolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateFirewallPolicyResponse
	GetStatusCode() *int32
	SetBody(v *UpdateFirewallPolicyResponseBody) *UpdateFirewallPolicyResponse
	GetBody() *UpdateFirewallPolicyResponseBody
}

type UpdateFirewallPolicyResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateFirewallPolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateFirewallPolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateFirewallPolicyResponse) GoString() string {
	return s.String()
}

func (s *UpdateFirewallPolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateFirewallPolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateFirewallPolicyResponse) GetBody() *UpdateFirewallPolicyResponseBody {
	return s.Body
}

func (s *UpdateFirewallPolicyResponse) SetHeaders(v map[string]*string) *UpdateFirewallPolicyResponse {
	s.Headers = v
	return s
}

func (s *UpdateFirewallPolicyResponse) SetStatusCode(v int32) *UpdateFirewallPolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateFirewallPolicyResponse) SetBody(v *UpdateFirewallPolicyResponseBody) *UpdateFirewallPolicyResponse {
	s.Body = v
	return s
}

func (s *UpdateFirewallPolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
