// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateTransformerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateTransformerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateTransformerResponse
	GetStatusCode() *int32
	SetBody(v *CreateTransformerResponseBody) *CreateTransformerResponse
	GetBody() *CreateTransformerResponseBody
}

type CreateTransformerResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateTransformerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateTransformerResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateTransformerResponse) GoString() string {
	return s.String()
}

func (s *CreateTransformerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateTransformerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateTransformerResponse) GetBody() *CreateTransformerResponseBody {
	return s.Body
}

func (s *CreateTransformerResponse) SetHeaders(v map[string]*string) *CreateTransformerResponse {
	s.Headers = v
	return s
}

func (s *CreateTransformerResponse) SetStatusCode(v int32) *CreateTransformerResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateTransformerResponse) SetBody(v *CreateTransformerResponseBody) *CreateTransformerResponse {
	s.Body = v
	return s
}

func (s *CreateTransformerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
