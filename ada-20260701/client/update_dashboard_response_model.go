// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDashboardResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateDashboardResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateDashboardResponse
	GetStatusCode() *int32
	SetBody(v *UpdateDashboardResponseBody) *UpdateDashboardResponse
	GetBody() *UpdateDashboardResponseBody
}

type UpdateDashboardResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateDashboardResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateDashboardResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateDashboardResponse) GoString() string {
	return s.String()
}

func (s *UpdateDashboardResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateDashboardResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateDashboardResponse) GetBody() *UpdateDashboardResponseBody {
	return s.Body
}

func (s *UpdateDashboardResponse) SetHeaders(v map[string]*string) *UpdateDashboardResponse {
	s.Headers = v
	return s
}

func (s *UpdateDashboardResponse) SetStatusCode(v int32) *UpdateDashboardResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateDashboardResponse) SetBody(v *UpdateDashboardResponseBody) *UpdateDashboardResponse {
	s.Body = v
	return s
}

func (s *UpdateDashboardResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
