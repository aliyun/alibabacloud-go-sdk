// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSatelliteExtensionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateSatelliteExtensionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateSatelliteExtensionResponse
	GetStatusCode() *int32
	SetBody(v *UpdateSatelliteExtensionResponseBody) *UpdateSatelliteExtensionResponse
	GetBody() *UpdateSatelliteExtensionResponseBody
}

type UpdateSatelliteExtensionResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateSatelliteExtensionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateSatelliteExtensionResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateSatelliteExtensionResponse) GoString() string {
	return s.String()
}

func (s *UpdateSatelliteExtensionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateSatelliteExtensionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateSatelliteExtensionResponse) GetBody() *UpdateSatelliteExtensionResponseBody {
	return s.Body
}

func (s *UpdateSatelliteExtensionResponse) SetHeaders(v map[string]*string) *UpdateSatelliteExtensionResponse {
	s.Headers = v
	return s
}

func (s *UpdateSatelliteExtensionResponse) SetStatusCode(v int32) *UpdateSatelliteExtensionResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateSatelliteExtensionResponse) SetBody(v *UpdateSatelliteExtensionResponseBody) *UpdateSatelliteExtensionResponse {
	s.Body = v
	return s
}

func (s *UpdateSatelliteExtensionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
