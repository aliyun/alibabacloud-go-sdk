// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCountIntegrationEventResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CountIntegrationEventResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CountIntegrationEventResponse
	GetStatusCode() *int32
	SetBody(v *CountIntegrationEventResponseBody) *CountIntegrationEventResponse
	GetBody() *CountIntegrationEventResponseBody
}

type CountIntegrationEventResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CountIntegrationEventResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CountIntegrationEventResponse) String() string {
	return dara.Prettify(s)
}

func (s CountIntegrationEventResponse) GoString() string {
	return s.String()
}

func (s *CountIntegrationEventResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CountIntegrationEventResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CountIntegrationEventResponse) GetBody() *CountIntegrationEventResponseBody {
	return s.Body
}

func (s *CountIntegrationEventResponse) SetHeaders(v map[string]*string) *CountIntegrationEventResponse {
	s.Headers = v
	return s
}

func (s *CountIntegrationEventResponse) SetStatusCode(v int32) *CountIntegrationEventResponse {
	s.StatusCode = &v
	return s
}

func (s *CountIntegrationEventResponse) SetBody(v *CountIntegrationEventResponseBody) *CountIntegrationEventResponse {
	s.Body = v
	return s
}

func (s *CountIntegrationEventResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
