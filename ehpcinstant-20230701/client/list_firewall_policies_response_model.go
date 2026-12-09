// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFirewallPoliciesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListFirewallPoliciesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListFirewallPoliciesResponse
	GetStatusCode() *int32
	SetBody(v *ListFirewallPoliciesResponseBody) *ListFirewallPoliciesResponse
	GetBody() *ListFirewallPoliciesResponseBody
}

type ListFirewallPoliciesResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListFirewallPoliciesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListFirewallPoliciesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListFirewallPoliciesResponse) GoString() string {
	return s.String()
}

func (s *ListFirewallPoliciesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListFirewallPoliciesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListFirewallPoliciesResponse) GetBody() *ListFirewallPoliciesResponseBody {
	return s.Body
}

func (s *ListFirewallPoliciesResponse) SetHeaders(v map[string]*string) *ListFirewallPoliciesResponse {
	s.Headers = v
	return s
}

func (s *ListFirewallPoliciesResponse) SetStatusCode(v int32) *ListFirewallPoliciesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListFirewallPoliciesResponse) SetBody(v *ListFirewallPoliciesResponseBody) *ListFirewallPoliciesResponse {
	s.Body = v
	return s
}

func (s *ListFirewallPoliciesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
