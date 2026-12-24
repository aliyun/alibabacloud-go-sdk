// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListBizConditionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListBizConditionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListBizConditionResponse
	GetStatusCode() *int32
	SetBody(v *ListBizConditionResponseBody) *ListBizConditionResponse
	GetBody() *ListBizConditionResponseBody
}

type ListBizConditionResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListBizConditionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListBizConditionResponse) String() string {
	return dara.Prettify(s)
}

func (s ListBizConditionResponse) GoString() string {
	return s.String()
}

func (s *ListBizConditionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListBizConditionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListBizConditionResponse) GetBody() *ListBizConditionResponseBody {
	return s.Body
}

func (s *ListBizConditionResponse) SetHeaders(v map[string]*string) *ListBizConditionResponse {
	s.Headers = v
	return s
}

func (s *ListBizConditionResponse) SetStatusCode(v int32) *ListBizConditionResponse {
	s.StatusCode = &v
	return s
}

func (s *ListBizConditionResponse) SetBody(v *ListBizConditionResponseBody) *ListBizConditionResponse {
	s.Body = v
	return s
}

func (s *ListBizConditionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
