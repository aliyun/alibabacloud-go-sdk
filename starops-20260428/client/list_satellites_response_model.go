// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSatellitesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListSatellitesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListSatellitesResponse
	GetStatusCode() *int32
	SetBody(v *ListSatellitesResponseBody) *ListSatellitesResponse
	GetBody() *ListSatellitesResponseBody
}

type ListSatellitesResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListSatellitesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListSatellitesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListSatellitesResponse) GoString() string {
	return s.String()
}

func (s *ListSatellitesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListSatellitesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListSatellitesResponse) GetBody() *ListSatellitesResponseBody {
	return s.Body
}

func (s *ListSatellitesResponse) SetHeaders(v map[string]*string) *ListSatellitesResponse {
	s.Headers = v
	return s
}

func (s *ListSatellitesResponse) SetStatusCode(v int32) *ListSatellitesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListSatellitesResponse) SetBody(v *ListSatellitesResponseBody) *ListSatellitesResponse {
	s.Body = v
	return s
}

func (s *ListSatellitesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
