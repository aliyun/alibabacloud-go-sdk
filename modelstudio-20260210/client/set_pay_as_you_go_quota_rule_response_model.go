// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetPayAsYouGoQuotaRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SetPayAsYouGoQuotaRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SetPayAsYouGoQuotaRuleResponse
	GetStatusCode() *int32
	SetBody(v *SetPayAsYouGoQuotaRuleResponseBody) *SetPayAsYouGoQuotaRuleResponse
	GetBody() *SetPayAsYouGoQuotaRuleResponseBody
}

type SetPayAsYouGoQuotaRuleResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SetPayAsYouGoQuotaRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SetPayAsYouGoQuotaRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s SetPayAsYouGoQuotaRuleResponse) GoString() string {
	return s.String()
}

func (s *SetPayAsYouGoQuotaRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SetPayAsYouGoQuotaRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SetPayAsYouGoQuotaRuleResponse) GetBody() *SetPayAsYouGoQuotaRuleResponseBody {
	return s.Body
}

func (s *SetPayAsYouGoQuotaRuleResponse) SetHeaders(v map[string]*string) *SetPayAsYouGoQuotaRuleResponse {
	s.Headers = v
	return s
}

func (s *SetPayAsYouGoQuotaRuleResponse) SetStatusCode(v int32) *SetPayAsYouGoQuotaRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *SetPayAsYouGoQuotaRuleResponse) SetBody(v *SetPayAsYouGoQuotaRuleResponseBody) *SetPayAsYouGoQuotaRuleResponse {
	s.Body = v
	return s
}

func (s *SetPayAsYouGoQuotaRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
