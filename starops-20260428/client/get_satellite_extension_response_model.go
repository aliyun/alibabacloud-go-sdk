// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSatelliteExtensionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetSatelliteExtensionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetSatelliteExtensionResponse
	GetStatusCode() *int32
	SetBody(v *GetSatelliteExtensionResponseBody) *GetSatelliteExtensionResponse
	GetBody() *GetSatelliteExtensionResponseBody
}

type GetSatelliteExtensionResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetSatelliteExtensionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetSatelliteExtensionResponse) String() string {
	return dara.Prettify(s)
}

func (s GetSatelliteExtensionResponse) GoString() string {
	return s.String()
}

func (s *GetSatelliteExtensionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetSatelliteExtensionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetSatelliteExtensionResponse) GetBody() *GetSatelliteExtensionResponseBody {
	return s.Body
}

func (s *GetSatelliteExtensionResponse) SetHeaders(v map[string]*string) *GetSatelliteExtensionResponse {
	s.Headers = v
	return s
}

func (s *GetSatelliteExtensionResponse) SetStatusCode(v int32) *GetSatelliteExtensionResponse {
	s.StatusCode = &v
	return s
}

func (s *GetSatelliteExtensionResponse) SetBody(v *GetSatelliteExtensionResponseBody) *GetSatelliteExtensionResponse {
	s.Body = v
	return s
}

func (s *GetSatelliteExtensionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
