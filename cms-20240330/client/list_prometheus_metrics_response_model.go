// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPrometheusMetricsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListPrometheusMetricsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListPrometheusMetricsResponse
	GetStatusCode() *int32
	SetBody(v *ListPrometheusMetricsResponseBody) *ListPrometheusMetricsResponse
	GetBody() *ListPrometheusMetricsResponseBody
}

type ListPrometheusMetricsResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListPrometheusMetricsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListPrometheusMetricsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListPrometheusMetricsResponse) GoString() string {
	return s.String()
}

func (s *ListPrometheusMetricsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListPrometheusMetricsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListPrometheusMetricsResponse) GetBody() *ListPrometheusMetricsResponseBody {
	return s.Body
}

func (s *ListPrometheusMetricsResponse) SetHeaders(v map[string]*string) *ListPrometheusMetricsResponse {
	s.Headers = v
	return s
}

func (s *ListPrometheusMetricsResponse) SetStatusCode(v int32) *ListPrometheusMetricsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListPrometheusMetricsResponse) SetBody(v *ListPrometheusMetricsResponseBody) *ListPrometheusMetricsResponse {
	s.Body = v
	return s
}

func (s *ListPrometheusMetricsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
