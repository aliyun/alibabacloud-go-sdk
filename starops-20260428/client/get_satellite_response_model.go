// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSatelliteResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetSatelliteResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetSatelliteResponse
	GetStatusCode() *int32
	SetBody(v *GetSatelliteResponseBody) *GetSatelliteResponse
	GetBody() *GetSatelliteResponseBody
}

type GetSatelliteResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetSatelliteResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetSatelliteResponse) String() string {
	return dara.Prettify(s)
}

func (s GetSatelliteResponse) GoString() string {
	return s.String()
}

func (s *GetSatelliteResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetSatelliteResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetSatelliteResponse) GetBody() *GetSatelliteResponseBody {
	return s.Body
}

func (s *GetSatelliteResponse) SetHeaders(v map[string]*string) *GetSatelliteResponse {
	s.Headers = v
	return s
}

func (s *GetSatelliteResponse) SetStatusCode(v int32) *GetSatelliteResponse {
	s.StatusCode = &v
	return s
}

func (s *GetSatelliteResponse) SetBody(v *GetSatelliteResponseBody) *GetSatelliteResponse {
	s.Body = v
	return s
}

func (s *GetSatelliteResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
