// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteEnvTestReportResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteEnvTestReportResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteEnvTestReportResponse
	GetStatusCode() *int32
	SetBody(v *DeleteEnvTestReportResponseBody) *DeleteEnvTestReportResponse
	GetBody() *DeleteEnvTestReportResponseBody
}

type DeleteEnvTestReportResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteEnvTestReportResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteEnvTestReportResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteEnvTestReportResponse) GoString() string {
	return s.String()
}

func (s *DeleteEnvTestReportResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteEnvTestReportResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteEnvTestReportResponse) GetBody() *DeleteEnvTestReportResponseBody {
	return s.Body
}

func (s *DeleteEnvTestReportResponse) SetHeaders(v map[string]*string) *DeleteEnvTestReportResponse {
	s.Headers = v
	return s
}

func (s *DeleteEnvTestReportResponse) SetStatusCode(v int32) *DeleteEnvTestReportResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteEnvTestReportResponse) SetBody(v *DeleteEnvTestReportResponseBody) *DeleteEnvTestReportResponse {
	s.Body = v
	return s
}

func (s *DeleteEnvTestReportResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
