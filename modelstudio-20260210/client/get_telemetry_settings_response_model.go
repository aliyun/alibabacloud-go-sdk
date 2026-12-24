// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTelemetrySettingsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetTelemetrySettingsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetTelemetrySettingsResponse
	GetStatusCode() *int32
	SetBody(v *GetTelemetrySettingsResponseBody) *GetTelemetrySettingsResponse
	GetBody() *GetTelemetrySettingsResponseBody
}

type GetTelemetrySettingsResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetTelemetrySettingsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetTelemetrySettingsResponse) String() string {
	return dara.Prettify(s)
}

func (s GetTelemetrySettingsResponse) GoString() string {
	return s.String()
}

func (s *GetTelemetrySettingsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetTelemetrySettingsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetTelemetrySettingsResponse) GetBody() *GetTelemetrySettingsResponseBody {
	return s.Body
}

func (s *GetTelemetrySettingsResponse) SetHeaders(v map[string]*string) *GetTelemetrySettingsResponse {
	s.Headers = v
	return s
}

func (s *GetTelemetrySettingsResponse) SetStatusCode(v int32) *GetTelemetrySettingsResponse {
	s.StatusCode = &v
	return s
}

func (s *GetTelemetrySettingsResponse) SetBody(v *GetTelemetrySettingsResponseBody) *GetTelemetrySettingsResponse {
	s.Body = v
	return s
}

func (s *GetTelemetrySettingsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
