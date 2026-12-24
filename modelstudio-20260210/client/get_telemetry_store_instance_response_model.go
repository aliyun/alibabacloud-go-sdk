// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTelemetryStoreInstanceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetTelemetryStoreInstanceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetTelemetryStoreInstanceResponse
	GetStatusCode() *int32
	SetBody(v *GetTelemetryStoreInstanceResponseBody) *GetTelemetryStoreInstanceResponse
	GetBody() *GetTelemetryStoreInstanceResponseBody
}

type GetTelemetryStoreInstanceResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetTelemetryStoreInstanceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetTelemetryStoreInstanceResponse) String() string {
	return dara.Prettify(s)
}

func (s GetTelemetryStoreInstanceResponse) GoString() string {
	return s.String()
}

func (s *GetTelemetryStoreInstanceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetTelemetryStoreInstanceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetTelemetryStoreInstanceResponse) GetBody() *GetTelemetryStoreInstanceResponseBody {
	return s.Body
}

func (s *GetTelemetryStoreInstanceResponse) SetHeaders(v map[string]*string) *GetTelemetryStoreInstanceResponse {
	s.Headers = v
	return s
}

func (s *GetTelemetryStoreInstanceResponse) SetStatusCode(v int32) *GetTelemetryStoreInstanceResponse {
	s.StatusCode = &v
	return s
}

func (s *GetTelemetryStoreInstanceResponse) SetBody(v *GetTelemetryStoreInstanceResponseBody) *GetTelemetryStoreInstanceResponse {
	s.Body = v
	return s
}

func (s *GetTelemetryStoreInstanceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
