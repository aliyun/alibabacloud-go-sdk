// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSatelliteExtensionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteSatelliteExtensionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteSatelliteExtensionResponse
	GetStatusCode() *int32
	SetBody(v *DeleteSatelliteExtensionResponseBody) *DeleteSatelliteExtensionResponse
	GetBody() *DeleteSatelliteExtensionResponseBody
}

type DeleteSatelliteExtensionResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteSatelliteExtensionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteSatelliteExtensionResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteSatelliteExtensionResponse) GoString() string {
	return s.String()
}

func (s *DeleteSatelliteExtensionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteSatelliteExtensionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteSatelliteExtensionResponse) GetBody() *DeleteSatelliteExtensionResponseBody {
	return s.Body
}

func (s *DeleteSatelliteExtensionResponse) SetHeaders(v map[string]*string) *DeleteSatelliteExtensionResponse {
	s.Headers = v
	return s
}

func (s *DeleteSatelliteExtensionResponse) SetStatusCode(v int32) *DeleteSatelliteExtensionResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteSatelliteExtensionResponse) SetBody(v *DeleteSatelliteExtensionResponseBody) *DeleteSatelliteExtensionResponse {
	s.Body = v
	return s
}

func (s *DeleteSatelliteExtensionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
