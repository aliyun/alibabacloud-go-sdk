// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCheckConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateCheckConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateCheckConfigResponse
	GetStatusCode() *int32
	SetBody(v *CreateCheckConfigResponseBody) *CreateCheckConfigResponse
	GetBody() *CreateCheckConfigResponseBody
}

type CreateCheckConfigResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateCheckConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateCheckConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateCheckConfigResponse) GoString() string {
	return s.String()
}

func (s *CreateCheckConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateCheckConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateCheckConfigResponse) GetBody() *CreateCheckConfigResponseBody {
	return s.Body
}

func (s *CreateCheckConfigResponse) SetHeaders(v map[string]*string) *CreateCheckConfigResponse {
	s.Headers = v
	return s
}

func (s *CreateCheckConfigResponse) SetStatusCode(v int32) *CreateCheckConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateCheckConfigResponse) SetBody(v *CreateCheckConfigResponseBody) *CreateCheckConfigResponse {
	s.Body = v
	return s
}

func (s *CreateCheckConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
