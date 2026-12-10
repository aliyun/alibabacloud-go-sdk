// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRenderAlertMetricResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RenderAlertMetricResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RenderAlertMetricResponse
	GetStatusCode() *int32
	SetBody(v *RenderAlertMetricResponseBody) *RenderAlertMetricResponse
	GetBody() *RenderAlertMetricResponseBody
}

type RenderAlertMetricResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RenderAlertMetricResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RenderAlertMetricResponse) String() string {
	return dara.Prettify(s)
}

func (s RenderAlertMetricResponse) GoString() string {
	return s.String()
}

func (s *RenderAlertMetricResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RenderAlertMetricResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RenderAlertMetricResponse) GetBody() *RenderAlertMetricResponseBody {
	return s.Body
}

func (s *RenderAlertMetricResponse) SetHeaders(v map[string]*string) *RenderAlertMetricResponse {
	s.Headers = v
	return s
}

func (s *RenderAlertMetricResponse) SetStatusCode(v int32) *RenderAlertMetricResponse {
	s.StatusCode = &v
	return s
}

func (s *RenderAlertMetricResponse) SetBody(v *RenderAlertMetricResponseBody) *RenderAlertMetricResponse {
	s.Body = v
	return s
}

func (s *RenderAlertMetricResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
