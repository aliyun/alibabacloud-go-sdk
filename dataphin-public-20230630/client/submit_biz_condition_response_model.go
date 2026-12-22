// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitBizConditionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitBizConditionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitBizConditionResponse
	GetStatusCode() *int32
	SetBody(v *SubmitBizConditionResponseBody) *SubmitBizConditionResponse
	GetBody() *SubmitBizConditionResponseBody
}

type SubmitBizConditionResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitBizConditionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitBizConditionResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitBizConditionResponse) GoString() string {
	return s.String()
}

func (s *SubmitBizConditionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitBizConditionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitBizConditionResponse) GetBody() *SubmitBizConditionResponseBody {
	return s.Body
}

func (s *SubmitBizConditionResponse) SetHeaders(v map[string]*string) *SubmitBizConditionResponse {
	s.Headers = v
	return s
}

func (s *SubmitBizConditionResponse) SetStatusCode(v int32) *SubmitBizConditionResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitBizConditionResponse) SetBody(v *SubmitBizConditionResponseBody) *SubmitBizConditionResponse {
	s.Body = v
	return s
}

func (s *SubmitBizConditionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
