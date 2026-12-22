// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateBizConditionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateBizConditionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateBizConditionResponse
	GetStatusCode() *int32
	SetBody(v *CreateBizConditionResponseBody) *CreateBizConditionResponse
	GetBody() *CreateBizConditionResponseBody
}

type CreateBizConditionResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateBizConditionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateBizConditionResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateBizConditionResponse) GoString() string {
	return s.String()
}

func (s *CreateBizConditionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateBizConditionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateBizConditionResponse) GetBody() *CreateBizConditionResponseBody {
	return s.Body
}

func (s *CreateBizConditionResponse) SetHeaders(v map[string]*string) *CreateBizConditionResponse {
	s.Headers = v
	return s
}

func (s *CreateBizConditionResponse) SetStatusCode(v int32) *CreateBizConditionResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateBizConditionResponse) SetBody(v *CreateBizConditionResponseBody) *CreateBizConditionResponse {
	s.Body = v
	return s
}

func (s *CreateBizConditionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
