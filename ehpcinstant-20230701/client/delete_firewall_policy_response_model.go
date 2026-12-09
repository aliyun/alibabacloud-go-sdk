// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteFirewallPolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteFirewallPolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteFirewallPolicyResponse
	GetStatusCode() *int32
	SetBody(v *DeleteFirewallPolicyResponseBody) *DeleteFirewallPolicyResponse
	GetBody() *DeleteFirewallPolicyResponseBody
}

type DeleteFirewallPolicyResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteFirewallPolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteFirewallPolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteFirewallPolicyResponse) GoString() string {
	return s.String()
}

func (s *DeleteFirewallPolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteFirewallPolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteFirewallPolicyResponse) GetBody() *DeleteFirewallPolicyResponseBody {
	return s.Body
}

func (s *DeleteFirewallPolicyResponse) SetHeaders(v map[string]*string) *DeleteFirewallPolicyResponse {
	s.Headers = v
	return s
}

func (s *DeleteFirewallPolicyResponse) SetStatusCode(v int32) *DeleteFirewallPolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteFirewallPolicyResponse) SetBody(v *DeleteFirewallPolicyResponseBody) *DeleteFirewallPolicyResponse {
	s.Body = v
	return s
}

func (s *DeleteFirewallPolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
