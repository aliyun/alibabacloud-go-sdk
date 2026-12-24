// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableTelemetryResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DisableTelemetryResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DisableTelemetryResponse
	GetStatusCode() *int32
	SetBody(v *DisableTelemetryResponseBody) *DisableTelemetryResponse
	GetBody() *DisableTelemetryResponseBody
}

type DisableTelemetryResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DisableTelemetryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DisableTelemetryResponse) String() string {
	return dara.Prettify(s)
}

func (s DisableTelemetryResponse) GoString() string {
	return s.String()
}

func (s *DisableTelemetryResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DisableTelemetryResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DisableTelemetryResponse) GetBody() *DisableTelemetryResponseBody {
	return s.Body
}

func (s *DisableTelemetryResponse) SetHeaders(v map[string]*string) *DisableTelemetryResponse {
	s.Headers = v
	return s
}

func (s *DisableTelemetryResponse) SetStatusCode(v int32) *DisableTelemetryResponse {
	s.StatusCode = &v
	return s
}

func (s *DisableTelemetryResponse) SetBody(v *DisableTelemetryResponseBody) *DisableTelemetryResponse {
	s.Body = v
	return s
}

func (s *DisableTelemetryResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
