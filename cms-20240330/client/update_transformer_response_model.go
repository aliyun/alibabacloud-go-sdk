// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTransformerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateTransformerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateTransformerResponse
	GetStatusCode() *int32
	SetBody(v *UpdateTransformerResponseBody) *UpdateTransformerResponse
	GetBody() *UpdateTransformerResponseBody
}

type UpdateTransformerResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateTransformerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateTransformerResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateTransformerResponse) GoString() string {
	return s.String()
}

func (s *UpdateTransformerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateTransformerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateTransformerResponse) GetBody() *UpdateTransformerResponseBody {
	return s.Body
}

func (s *UpdateTransformerResponse) SetHeaders(v map[string]*string) *UpdateTransformerResponse {
	s.Headers = v
	return s
}

func (s *UpdateTransformerResponse) SetStatusCode(v int32) *UpdateTransformerResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateTransformerResponse) SetBody(v *UpdateTransformerResponseBody) *UpdateTransformerResponse {
	s.Body = v
	return s
}

func (s *UpdateTransformerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
