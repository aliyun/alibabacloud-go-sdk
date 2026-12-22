// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCompositeBizConditionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateCompositeBizConditionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateCompositeBizConditionResponse
	GetStatusCode() *int32
	SetBody(v *CreateCompositeBizConditionResponseBody) *CreateCompositeBizConditionResponse
	GetBody() *CreateCompositeBizConditionResponseBody
}

type CreateCompositeBizConditionResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateCompositeBizConditionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateCompositeBizConditionResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateCompositeBizConditionResponse) GoString() string {
	return s.String()
}

func (s *CreateCompositeBizConditionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateCompositeBizConditionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateCompositeBizConditionResponse) GetBody() *CreateCompositeBizConditionResponseBody {
	return s.Body
}

func (s *CreateCompositeBizConditionResponse) SetHeaders(v map[string]*string) *CreateCompositeBizConditionResponse {
	s.Headers = v
	return s
}

func (s *CreateCompositeBizConditionResponse) SetStatusCode(v int32) *CreateCompositeBizConditionResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateCompositeBizConditionResponse) SetBody(v *CreateCompositeBizConditionResponseBody) *CreateCompositeBizConditionResponse {
	s.Body = v
	return s
}

func (s *CreateCompositeBizConditionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
