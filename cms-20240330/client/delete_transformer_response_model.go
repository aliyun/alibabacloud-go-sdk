// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteTransformerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteTransformerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteTransformerResponse
	GetStatusCode() *int32
	SetBody(v *DeleteTransformerResponseBody) *DeleteTransformerResponse
	GetBody() *DeleteTransformerResponseBody
}

type DeleteTransformerResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteTransformerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteTransformerResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteTransformerResponse) GoString() string {
	return s.String()
}

func (s *DeleteTransformerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteTransformerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteTransformerResponse) GetBody() *DeleteTransformerResponseBody {
	return s.Body
}

func (s *DeleteTransformerResponse) SetHeaders(v map[string]*string) *DeleteTransformerResponse {
	s.Headers = v
	return s
}

func (s *DeleteTransformerResponse) SetStatusCode(v int32) *DeleteTransformerResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteTransformerResponse) SetBody(v *DeleteTransformerResponseBody) *DeleteTransformerResponse {
	s.Body = v
	return s
}

func (s *DeleteTransformerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
