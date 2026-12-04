// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSatelliteResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateSatelliteResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateSatelliteResponse
	GetStatusCode() *int32
	SetBody(v *UpdateSatelliteResponseBody) *UpdateSatelliteResponse
	GetBody() *UpdateSatelliteResponseBody
}

type UpdateSatelliteResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateSatelliteResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateSatelliteResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateSatelliteResponse) GoString() string {
	return s.String()
}

func (s *UpdateSatelliteResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateSatelliteResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateSatelliteResponse) GetBody() *UpdateSatelliteResponseBody {
	return s.Body
}

func (s *UpdateSatelliteResponse) SetHeaders(v map[string]*string) *UpdateSatelliteResponse {
	s.Headers = v
	return s
}

func (s *UpdateSatelliteResponse) SetStatusCode(v int32) *UpdateSatelliteResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateSatelliteResponse) SetBody(v *UpdateSatelliteResponseBody) *UpdateSatelliteResponse {
	s.Body = v
	return s
}

func (s *UpdateSatelliteResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
