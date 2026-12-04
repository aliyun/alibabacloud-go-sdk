// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSatelliteResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateSatelliteResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateSatelliteResponse
	GetStatusCode() *int32
	SetBody(v *CreateSatelliteResponseBody) *CreateSatelliteResponse
	GetBody() *CreateSatelliteResponseBody
}

type CreateSatelliteResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateSatelliteResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateSatelliteResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateSatelliteResponse) GoString() string {
	return s.String()
}

func (s *CreateSatelliteResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateSatelliteResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateSatelliteResponse) GetBody() *CreateSatelliteResponseBody {
	return s.Body
}

func (s *CreateSatelliteResponse) SetHeaders(v map[string]*string) *CreateSatelliteResponse {
	s.Headers = v
	return s
}

func (s *CreateSatelliteResponse) SetStatusCode(v int32) *CreateSatelliteResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateSatelliteResponse) SetBody(v *CreateSatelliteResponseBody) *CreateSatelliteResponse {
	s.Body = v
	return s
}

func (s *CreateSatelliteResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
