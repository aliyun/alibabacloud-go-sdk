// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateNodeAttributeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateNodeAttributeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateNodeAttributeResponse
	GetStatusCode() *int32
	SetBody(v *UpdateNodeAttributeResponseBody) *UpdateNodeAttributeResponse
	GetBody() *UpdateNodeAttributeResponseBody
}

type UpdateNodeAttributeResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateNodeAttributeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateNodeAttributeResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateNodeAttributeResponse) GoString() string {
	return s.String()
}

func (s *UpdateNodeAttributeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateNodeAttributeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateNodeAttributeResponse) GetBody() *UpdateNodeAttributeResponseBody {
	return s.Body
}

func (s *UpdateNodeAttributeResponse) SetHeaders(v map[string]*string) *UpdateNodeAttributeResponse {
	s.Headers = v
	return s
}

func (s *UpdateNodeAttributeResponse) SetStatusCode(v int32) *UpdateNodeAttributeResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateNodeAttributeResponse) SetBody(v *UpdateNodeAttributeResponseBody) *UpdateNodeAttributeResponse {
	s.Body = v
	return s
}

func (s *UpdateNodeAttributeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
