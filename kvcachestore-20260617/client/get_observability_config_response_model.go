// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetObservabilityConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetObservabilityConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetObservabilityConfigResponse
	GetStatusCode() *int32
	SetBody(v *GetObservabilityConfigResponseBody) *GetObservabilityConfigResponse
	GetBody() *GetObservabilityConfigResponseBody
}

type GetObservabilityConfigResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetObservabilityConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetObservabilityConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s GetObservabilityConfigResponse) GoString() string {
	return s.String()
}

func (s *GetObservabilityConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetObservabilityConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetObservabilityConfigResponse) GetBody() *GetObservabilityConfigResponseBody {
	return s.Body
}

func (s *GetObservabilityConfigResponse) SetHeaders(v map[string]*string) *GetObservabilityConfigResponse {
	s.Headers = v
	return s
}

func (s *GetObservabilityConfigResponse) SetStatusCode(v int32) *GetObservabilityConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *GetObservabilityConfigResponse) SetBody(v *GetObservabilityConfigResponseBody) *GetObservabilityConfigResponse {
	s.Body = v
	return s
}

func (s *GetObservabilityConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
