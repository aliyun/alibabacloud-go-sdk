// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateBizConditionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateBizConditionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateBizConditionResponse
	GetStatusCode() *int32
	SetBody(v *UpdateBizConditionResponseBody) *UpdateBizConditionResponse
	GetBody() *UpdateBizConditionResponseBody
}

type UpdateBizConditionResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateBizConditionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateBizConditionResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateBizConditionResponse) GoString() string {
	return s.String()
}

func (s *UpdateBizConditionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateBizConditionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateBizConditionResponse) GetBody() *UpdateBizConditionResponseBody {
	return s.Body
}

func (s *UpdateBizConditionResponse) SetHeaders(v map[string]*string) *UpdateBizConditionResponse {
	s.Headers = v
	return s
}

func (s *UpdateBizConditionResponse) SetStatusCode(v int32) *UpdateBizConditionResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateBizConditionResponse) SetBody(v *UpdateBizConditionResponseBody) *UpdateBizConditionResponse {
	s.Body = v
	return s
}

func (s *UpdateBizConditionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
