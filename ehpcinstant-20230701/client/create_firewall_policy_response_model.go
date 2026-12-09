// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFirewallPolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateFirewallPolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateFirewallPolicyResponse
	GetStatusCode() *int32
	SetBody(v *CreateFirewallPolicyResponseBody) *CreateFirewallPolicyResponse
	GetBody() *CreateFirewallPolicyResponseBody
}

type CreateFirewallPolicyResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateFirewallPolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateFirewallPolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateFirewallPolicyResponse) GoString() string {
	return s.String()
}

func (s *CreateFirewallPolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateFirewallPolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateFirewallPolicyResponse) GetBody() *CreateFirewallPolicyResponseBody {
	return s.Body
}

func (s *CreateFirewallPolicyResponse) SetHeaders(v map[string]*string) *CreateFirewallPolicyResponse {
	s.Headers = v
	return s
}

func (s *CreateFirewallPolicyResponse) SetStatusCode(v int32) *CreateFirewallPolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateFirewallPolicyResponse) SetBody(v *CreateFirewallPolicyResponseBody) *CreateFirewallPolicyResponse {
	s.Body = v
	return s
}

func (s *CreateFirewallPolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
