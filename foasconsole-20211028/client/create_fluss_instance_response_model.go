// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFlussInstanceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateFlussInstanceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateFlussInstanceResponse
	GetStatusCode() *int32
	SetBody(v *CreateFlussInstanceResponseBody) *CreateFlussInstanceResponse
	GetBody() *CreateFlussInstanceResponseBody
}

type CreateFlussInstanceResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateFlussInstanceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateFlussInstanceResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateFlussInstanceResponse) GoString() string {
	return s.String()
}

func (s *CreateFlussInstanceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateFlussInstanceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateFlussInstanceResponse) GetBody() *CreateFlussInstanceResponseBody {
	return s.Body
}

func (s *CreateFlussInstanceResponse) SetHeaders(v map[string]*string) *CreateFlussInstanceResponse {
	s.Headers = v
	return s
}

func (s *CreateFlussInstanceResponse) SetStatusCode(v int32) *CreateFlussInstanceResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateFlussInstanceResponse) SetBody(v *CreateFlussInstanceResponseBody) *CreateFlussInstanceResponse {
	s.Body = v
	return s
}

func (s *CreateFlussInstanceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
