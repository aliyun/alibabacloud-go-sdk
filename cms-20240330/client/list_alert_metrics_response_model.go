// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAlertMetricsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAlertMetricsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAlertMetricsResponse
	GetStatusCode() *int32
	SetBody(v *ListAlertMetricsResponseBody) *ListAlertMetricsResponse
	GetBody() *ListAlertMetricsResponseBody
}

type ListAlertMetricsResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAlertMetricsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAlertMetricsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAlertMetricsResponse) GoString() string {
	return s.String()
}

func (s *ListAlertMetricsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAlertMetricsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAlertMetricsResponse) GetBody() *ListAlertMetricsResponseBody {
	return s.Body
}

func (s *ListAlertMetricsResponse) SetHeaders(v map[string]*string) *ListAlertMetricsResponse {
	s.Headers = v
	return s
}

func (s *ListAlertMetricsResponse) SetStatusCode(v int32) *ListAlertMetricsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAlertMetricsResponse) SetBody(v *ListAlertMetricsResponseBody) *ListAlertMetricsResponse {
	s.Body = v
	return s
}

func (s *ListAlertMetricsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
