// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSatelliteExtensionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateSatelliteExtensionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateSatelliteExtensionResponse
	GetStatusCode() *int32
	SetBody(v *CreateSatelliteExtensionResponseBody) *CreateSatelliteExtensionResponse
	GetBody() *CreateSatelliteExtensionResponseBody
}

type CreateSatelliteExtensionResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateSatelliteExtensionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateSatelliteExtensionResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateSatelliteExtensionResponse) GoString() string {
	return s.String()
}

func (s *CreateSatelliteExtensionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateSatelliteExtensionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateSatelliteExtensionResponse) GetBody() *CreateSatelliteExtensionResponseBody {
	return s.Body
}

func (s *CreateSatelliteExtensionResponse) SetHeaders(v map[string]*string) *CreateSatelliteExtensionResponse {
	s.Headers = v
	return s
}

func (s *CreateSatelliteExtensionResponse) SetStatusCode(v int32) *CreateSatelliteExtensionResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateSatelliteExtensionResponse) SetBody(v *CreateSatelliteExtensionResponseBody) *CreateSatelliteExtensionResponse {
	s.Body = v
	return s
}

func (s *CreateSatelliteExtensionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
