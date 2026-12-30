// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryPayAsYouGoQuotaRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *QueryPayAsYouGoQuotaRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *QueryPayAsYouGoQuotaRuleResponse
	GetStatusCode() *int32
	SetBody(v *QueryPayAsYouGoQuotaRuleResponseBody) *QueryPayAsYouGoQuotaRuleResponse
	GetBody() *QueryPayAsYouGoQuotaRuleResponseBody
}

type QueryPayAsYouGoQuotaRuleResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryPayAsYouGoQuotaRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryPayAsYouGoQuotaRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s QueryPayAsYouGoQuotaRuleResponse) GoString() string {
	return s.String()
}

func (s *QueryPayAsYouGoQuotaRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *QueryPayAsYouGoQuotaRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *QueryPayAsYouGoQuotaRuleResponse) GetBody() *QueryPayAsYouGoQuotaRuleResponseBody {
	return s.Body
}

func (s *QueryPayAsYouGoQuotaRuleResponse) SetHeaders(v map[string]*string) *QueryPayAsYouGoQuotaRuleResponse {
	s.Headers = v
	return s
}

func (s *QueryPayAsYouGoQuotaRuleResponse) SetStatusCode(v int32) *QueryPayAsYouGoQuotaRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryPayAsYouGoQuotaRuleResponse) SetBody(v *QueryPayAsYouGoQuotaRuleResponseBody) *QueryPayAsYouGoQuotaRuleResponse {
	s.Body = v
	return s
}

func (s *QueryPayAsYouGoQuotaRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
