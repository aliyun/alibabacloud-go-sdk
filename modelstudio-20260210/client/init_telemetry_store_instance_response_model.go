// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInitTelemetryStoreInstanceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *InitTelemetryStoreInstanceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *InitTelemetryStoreInstanceResponse
	GetStatusCode() *int32
	SetBody(v *InitTelemetryStoreInstanceResponseBody) *InitTelemetryStoreInstanceResponse
	GetBody() *InitTelemetryStoreInstanceResponseBody
}

type InitTelemetryStoreInstanceResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *InitTelemetryStoreInstanceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s InitTelemetryStoreInstanceResponse) String() string {
	return dara.Prettify(s)
}

func (s InitTelemetryStoreInstanceResponse) GoString() string {
	return s.String()
}

func (s *InitTelemetryStoreInstanceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *InitTelemetryStoreInstanceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *InitTelemetryStoreInstanceResponse) GetBody() *InitTelemetryStoreInstanceResponseBody {
	return s.Body
}

func (s *InitTelemetryStoreInstanceResponse) SetHeaders(v map[string]*string) *InitTelemetryStoreInstanceResponse {
	s.Headers = v
	return s
}

func (s *InitTelemetryStoreInstanceResponse) SetStatusCode(v int32) *InitTelemetryStoreInstanceResponse {
	s.StatusCode = &v
	return s
}

func (s *InitTelemetryStoreInstanceResponse) SetBody(v *InitTelemetryStoreInstanceResponseBody) *InitTelemetryStoreInstanceResponse {
	s.Body = v
	return s
}

func (s *InitTelemetryStoreInstanceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
