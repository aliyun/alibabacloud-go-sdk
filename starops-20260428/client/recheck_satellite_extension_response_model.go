// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRecheckSatelliteExtensionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RecheckSatelliteExtensionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RecheckSatelliteExtensionResponse
	GetStatusCode() *int32
	SetBody(v *RecheckSatelliteExtensionResponseBody) *RecheckSatelliteExtensionResponse
	GetBody() *RecheckSatelliteExtensionResponseBody
}

type RecheckSatelliteExtensionResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RecheckSatelliteExtensionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RecheckSatelliteExtensionResponse) String() string {
	return dara.Prettify(s)
}

func (s RecheckSatelliteExtensionResponse) GoString() string {
	return s.String()
}

func (s *RecheckSatelliteExtensionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RecheckSatelliteExtensionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RecheckSatelliteExtensionResponse) GetBody() *RecheckSatelliteExtensionResponseBody {
	return s.Body
}

func (s *RecheckSatelliteExtensionResponse) SetHeaders(v map[string]*string) *RecheckSatelliteExtensionResponse {
	s.Headers = v
	return s
}

func (s *RecheckSatelliteExtensionResponse) SetStatusCode(v int32) *RecheckSatelliteExtensionResponse {
	s.StatusCode = &v
	return s
}

func (s *RecheckSatelliteExtensionResponse) SetBody(v *RecheckSatelliteExtensionResponseBody) *RecheckSatelliteExtensionResponse {
	s.Body = v
	return s
}

func (s *RecheckSatelliteExtensionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
