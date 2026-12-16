// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFileDetectCustomRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateFileDetectCustomRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateFileDetectCustomRuleResponse
	GetStatusCode() *int32
	SetBody(v *CreateFileDetectCustomRuleResponseBody) *CreateFileDetectCustomRuleResponse
	GetBody() *CreateFileDetectCustomRuleResponseBody
}

type CreateFileDetectCustomRuleResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateFileDetectCustomRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateFileDetectCustomRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateFileDetectCustomRuleResponse) GoString() string {
	return s.String()
}

func (s *CreateFileDetectCustomRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateFileDetectCustomRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateFileDetectCustomRuleResponse) GetBody() *CreateFileDetectCustomRuleResponseBody {
	return s.Body
}

func (s *CreateFileDetectCustomRuleResponse) SetHeaders(v map[string]*string) *CreateFileDetectCustomRuleResponse {
	s.Headers = v
	return s
}

func (s *CreateFileDetectCustomRuleResponse) SetStatusCode(v int32) *CreateFileDetectCustomRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateFileDetectCustomRuleResponse) SetBody(v *CreateFileDetectCustomRuleResponseBody) *CreateFileDetectCustomRuleResponse {
	s.Body = v
	return s
}

func (s *CreateFileDetectCustomRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
