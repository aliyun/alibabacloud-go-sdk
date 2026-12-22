// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCompositeBizConditionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateCompositeBizConditionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateCompositeBizConditionResponse
	GetStatusCode() *int32
	SetBody(v *UpdateCompositeBizConditionResponseBody) *UpdateCompositeBizConditionResponse
	GetBody() *UpdateCompositeBizConditionResponseBody
}

type UpdateCompositeBizConditionResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateCompositeBizConditionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateCompositeBizConditionResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateCompositeBizConditionResponse) GoString() string {
	return s.String()
}

func (s *UpdateCompositeBizConditionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateCompositeBizConditionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateCompositeBizConditionResponse) GetBody() *UpdateCompositeBizConditionResponseBody {
	return s.Body
}

func (s *UpdateCompositeBizConditionResponse) SetHeaders(v map[string]*string) *UpdateCompositeBizConditionResponse {
	s.Headers = v
	return s
}

func (s *UpdateCompositeBizConditionResponse) SetStatusCode(v int32) *UpdateCompositeBizConditionResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateCompositeBizConditionResponse) SetBody(v *UpdateCompositeBizConditionResponseBody) *UpdateCompositeBizConditionResponse {
	s.Body = v
	return s
}

func (s *UpdateCompositeBizConditionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
