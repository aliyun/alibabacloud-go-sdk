// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSatelliteResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteSatelliteResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteSatelliteResponse
	GetStatusCode() *int32
	SetBody(v *DeleteSatelliteResponseBody) *DeleteSatelliteResponse
	GetBody() *DeleteSatelliteResponseBody
}

type DeleteSatelliteResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteSatelliteResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteSatelliteResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteSatelliteResponse) GoString() string {
	return s.String()
}

func (s *DeleteSatelliteResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteSatelliteResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteSatelliteResponse) GetBody() *DeleteSatelliteResponseBody {
	return s.Body
}

func (s *DeleteSatelliteResponse) SetHeaders(v map[string]*string) *DeleteSatelliteResponse {
	s.Headers = v
	return s
}

func (s *DeleteSatelliteResponse) SetStatusCode(v int32) *DeleteSatelliteResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteSatelliteResponse) SetBody(v *DeleteSatelliteResponseBody) *DeleteSatelliteResponse {
	s.Body = v
	return s
}

func (s *DeleteSatelliteResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
