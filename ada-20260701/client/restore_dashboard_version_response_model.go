// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRestoreDashboardVersionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RestoreDashboardVersionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RestoreDashboardVersionResponse
	GetStatusCode() *int32
	SetBody(v *RestoreDashboardVersionResponseBody) *RestoreDashboardVersionResponse
	GetBody() *RestoreDashboardVersionResponseBody
}

type RestoreDashboardVersionResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RestoreDashboardVersionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RestoreDashboardVersionResponse) String() string {
	return dara.Prettify(s)
}

func (s RestoreDashboardVersionResponse) GoString() string {
	return s.String()
}

func (s *RestoreDashboardVersionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RestoreDashboardVersionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RestoreDashboardVersionResponse) GetBody() *RestoreDashboardVersionResponseBody {
	return s.Body
}

func (s *RestoreDashboardVersionResponse) SetHeaders(v map[string]*string) *RestoreDashboardVersionResponse {
	s.Headers = v
	return s
}

func (s *RestoreDashboardVersionResponse) SetStatusCode(v int32) *RestoreDashboardVersionResponse {
	s.StatusCode = &v
	return s
}

func (s *RestoreDashboardVersionResponse) SetBody(v *RestoreDashboardVersionResponseBody) *RestoreDashboardVersionResponse {
	s.Body = v
	return s
}

func (s *RestoreDashboardVersionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
