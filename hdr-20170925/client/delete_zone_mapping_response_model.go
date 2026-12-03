// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteZoneMappingResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteZoneMappingResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteZoneMappingResponse
	GetStatusCode() *int32
	SetBody(v *DeleteZoneMappingResponseBody) *DeleteZoneMappingResponse
	GetBody() *DeleteZoneMappingResponseBody
}

type DeleteZoneMappingResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteZoneMappingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteZoneMappingResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteZoneMappingResponse) GoString() string {
	return s.String()
}

func (s *DeleteZoneMappingResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteZoneMappingResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteZoneMappingResponse) GetBody() *DeleteZoneMappingResponseBody {
	return s.Body
}

func (s *DeleteZoneMappingResponse) SetHeaders(v map[string]*string) *DeleteZoneMappingResponse {
	s.Headers = v
	return s
}

func (s *DeleteZoneMappingResponse) SetStatusCode(v int32) *DeleteZoneMappingResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteZoneMappingResponse) SetBody(v *DeleteZoneMappingResponseBody) *DeleteZoneMappingResponse {
	s.Body = v
	return s
}

func (s *DeleteZoneMappingResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
