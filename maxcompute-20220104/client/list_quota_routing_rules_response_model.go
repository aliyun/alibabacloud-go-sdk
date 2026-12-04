// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListQuotaRoutingRulesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListQuotaRoutingRulesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListQuotaRoutingRulesResponse
	GetStatusCode() *int32
	SetBody(v *ListQuotaRoutingRulesResponseBody) *ListQuotaRoutingRulesResponse
	GetBody() *ListQuotaRoutingRulesResponseBody
}

type ListQuotaRoutingRulesResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListQuotaRoutingRulesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListQuotaRoutingRulesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListQuotaRoutingRulesResponse) GoString() string {
	return s.String()
}

func (s *ListQuotaRoutingRulesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListQuotaRoutingRulesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListQuotaRoutingRulesResponse) GetBody() *ListQuotaRoutingRulesResponseBody {
	return s.Body
}

func (s *ListQuotaRoutingRulesResponse) SetHeaders(v map[string]*string) *ListQuotaRoutingRulesResponse {
	s.Headers = v
	return s
}

func (s *ListQuotaRoutingRulesResponse) SetStatusCode(v int32) *ListQuotaRoutingRulesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListQuotaRoutingRulesResponse) SetBody(v *ListQuotaRoutingRulesResponseBody) *ListQuotaRoutingRulesResponse {
	s.Body = v
	return s
}

func (s *ListQuotaRoutingRulesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
