// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSatelliteExtensionsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListSatelliteExtensionsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListSatelliteExtensionsResponse
	GetStatusCode() *int32
	SetBody(v *ListSatelliteExtensionsResponseBody) *ListSatelliteExtensionsResponse
	GetBody() *ListSatelliteExtensionsResponseBody
}

type ListSatelliteExtensionsResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListSatelliteExtensionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListSatelliteExtensionsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListSatelliteExtensionsResponse) GoString() string {
	return s.String()
}

func (s *ListSatelliteExtensionsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListSatelliteExtensionsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListSatelliteExtensionsResponse) GetBody() *ListSatelliteExtensionsResponseBody {
	return s.Body
}

func (s *ListSatelliteExtensionsResponse) SetHeaders(v map[string]*string) *ListSatelliteExtensionsResponse {
	s.Headers = v
	return s
}

func (s *ListSatelliteExtensionsResponse) SetStatusCode(v int32) *ListSatelliteExtensionsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListSatelliteExtensionsResponse) SetBody(v *ListSatelliteExtensionsResponseBody) *ListSatelliteExtensionsResponse {
	s.Body = v
	return s
}

func (s *ListSatelliteExtensionsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
