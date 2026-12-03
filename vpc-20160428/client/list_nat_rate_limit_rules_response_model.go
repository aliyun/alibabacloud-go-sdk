// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListNatRateLimitRulesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListNatRateLimitRulesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListNatRateLimitRulesResponse
	GetStatusCode() *int32
	SetBody(v *ListNatRateLimitRulesResponseBody) *ListNatRateLimitRulesResponse
	GetBody() *ListNatRateLimitRulesResponseBody
}

type ListNatRateLimitRulesResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListNatRateLimitRulesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListNatRateLimitRulesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListNatRateLimitRulesResponse) GoString() string {
	return s.String()
}

func (s *ListNatRateLimitRulesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListNatRateLimitRulesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListNatRateLimitRulesResponse) GetBody() *ListNatRateLimitRulesResponseBody {
	return s.Body
}

func (s *ListNatRateLimitRulesResponse) SetHeaders(v map[string]*string) *ListNatRateLimitRulesResponse {
	s.Headers = v
	return s
}

func (s *ListNatRateLimitRulesResponse) SetStatusCode(v int32) *ListNatRateLimitRulesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListNatRateLimitRulesResponse) SetBody(v *ListNatRateLimitRulesResponseBody) *ListNatRateLimitRulesResponse {
	s.Body = v
	return s
}

func (s *ListNatRateLimitRulesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
