// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateZoneMappingResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateZoneMappingResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateZoneMappingResponse
	GetStatusCode() *int32
	SetBody(v *CreateZoneMappingResponseBody) *CreateZoneMappingResponse
	GetBody() *CreateZoneMappingResponseBody
}

type CreateZoneMappingResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateZoneMappingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateZoneMappingResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateZoneMappingResponse) GoString() string {
	return s.String()
}

func (s *CreateZoneMappingResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateZoneMappingResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateZoneMappingResponse) GetBody() *CreateZoneMappingResponseBody {
	return s.Body
}

func (s *CreateZoneMappingResponse) SetHeaders(v map[string]*string) *CreateZoneMappingResponse {
	s.Headers = v
	return s
}

func (s *CreateZoneMappingResponse) SetStatusCode(v int32) *CreateZoneMappingResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateZoneMappingResponse) SetBody(v *CreateZoneMappingResponseBody) *CreateZoneMappingResponse {
	s.Body = v
	return s
}

func (s *CreateZoneMappingResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
