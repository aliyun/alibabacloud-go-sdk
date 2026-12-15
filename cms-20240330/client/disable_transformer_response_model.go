// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableTransformerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DisableTransformerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DisableTransformerResponse
	GetStatusCode() *int32
	SetBody(v *DisableTransformerResponseBody) *DisableTransformerResponse
	GetBody() *DisableTransformerResponseBody
}

type DisableTransformerResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DisableTransformerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DisableTransformerResponse) String() string {
	return dara.Prettify(s)
}

func (s DisableTransformerResponse) GoString() string {
	return s.String()
}

func (s *DisableTransformerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DisableTransformerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DisableTransformerResponse) GetBody() *DisableTransformerResponseBody {
	return s.Body
}

func (s *DisableTransformerResponse) SetHeaders(v map[string]*string) *DisableTransformerResponse {
	s.Headers = v
	return s
}

func (s *DisableTransformerResponse) SetStatusCode(v int32) *DisableTransformerResponse {
	s.StatusCode = &v
	return s
}

func (s *DisableTransformerResponse) SetBody(v *DisableTransformerResponseBody) *DisableTransformerResponse {
	s.Body = v
	return s
}

func (s *DisableTransformerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
