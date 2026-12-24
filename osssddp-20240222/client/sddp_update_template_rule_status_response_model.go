// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpUpdateTemplateRuleStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SddpUpdateTemplateRuleStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SddpUpdateTemplateRuleStatusResponse
	GetStatusCode() *int32
	SetBody(v *SddpUpdateTemplateRuleStatusResponseBody) *SddpUpdateTemplateRuleStatusResponse
	GetBody() *SddpUpdateTemplateRuleStatusResponseBody
}

type SddpUpdateTemplateRuleStatusResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SddpUpdateTemplateRuleStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SddpUpdateTemplateRuleStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s SddpUpdateTemplateRuleStatusResponse) GoString() string {
	return s.String()
}

func (s *SddpUpdateTemplateRuleStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SddpUpdateTemplateRuleStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SddpUpdateTemplateRuleStatusResponse) GetBody() *SddpUpdateTemplateRuleStatusResponseBody {
	return s.Body
}

func (s *SddpUpdateTemplateRuleStatusResponse) SetHeaders(v map[string]*string) *SddpUpdateTemplateRuleStatusResponse {
	s.Headers = v
	return s
}

func (s *SddpUpdateTemplateRuleStatusResponse) SetStatusCode(v int32) *SddpUpdateTemplateRuleStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *SddpUpdateTemplateRuleStatusResponse) SetBody(v *SddpUpdateTemplateRuleStatusResponseBody) *SddpUpdateTemplateRuleStatusResponse {
	s.Body = v
	return s
}

func (s *SddpUpdateTemplateRuleStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
