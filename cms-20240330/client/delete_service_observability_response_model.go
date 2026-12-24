// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteServiceObservabilityResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteServiceObservabilityResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteServiceObservabilityResponse
	GetStatusCode() *int32
	SetBody(v *DeleteServiceObservabilityResponseBody) *DeleteServiceObservabilityResponse
	GetBody() *DeleteServiceObservabilityResponseBody
}

type DeleteServiceObservabilityResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteServiceObservabilityResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteServiceObservabilityResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteServiceObservabilityResponse) GoString() string {
	return s.String()
}

func (s *DeleteServiceObservabilityResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteServiceObservabilityResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteServiceObservabilityResponse) GetBody() *DeleteServiceObservabilityResponseBody {
	return s.Body
}

func (s *DeleteServiceObservabilityResponse) SetHeaders(v map[string]*string) *DeleteServiceObservabilityResponse {
	s.Headers = v
	return s
}

func (s *DeleteServiceObservabilityResponse) SetStatusCode(v int32) *DeleteServiceObservabilityResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteServiceObservabilityResponse) SetBody(v *DeleteServiceObservabilityResponseBody) *DeleteServiceObservabilityResponse {
	s.Body = v
	return s
}

func (s *DeleteServiceObservabilityResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
