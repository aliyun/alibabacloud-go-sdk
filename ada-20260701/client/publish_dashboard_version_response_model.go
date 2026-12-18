// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPublishDashboardVersionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *PublishDashboardVersionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *PublishDashboardVersionResponse
	GetStatusCode() *int32
	SetBody(v *PublishDashboardVersionResponseBody) *PublishDashboardVersionResponse
	GetBody() *PublishDashboardVersionResponseBody
}

type PublishDashboardVersionResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *PublishDashboardVersionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s PublishDashboardVersionResponse) String() string {
	return dara.Prettify(s)
}

func (s PublishDashboardVersionResponse) GoString() string {
	return s.String()
}

func (s *PublishDashboardVersionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *PublishDashboardVersionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *PublishDashboardVersionResponse) GetBody() *PublishDashboardVersionResponseBody {
	return s.Body
}

func (s *PublishDashboardVersionResponse) SetHeaders(v map[string]*string) *PublishDashboardVersionResponse {
	s.Headers = v
	return s
}

func (s *PublishDashboardVersionResponse) SetStatusCode(v int32) *PublishDashboardVersionResponse {
	s.StatusCode = &v
	return s
}

func (s *PublishDashboardVersionResponse) SetBody(v *PublishDashboardVersionResponseBody) *PublishDashboardVersionResponse {
	s.Body = v
	return s
}

func (s *PublishDashboardVersionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
