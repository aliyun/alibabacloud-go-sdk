// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDashboardResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateDashboardResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateDashboardResponse
	GetStatusCode() *int32
	SetBody(v *CreateDashboardResponseBody) *CreateDashboardResponse
	GetBody() *CreateDashboardResponseBody
}

type CreateDashboardResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateDashboardResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateDashboardResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateDashboardResponse) GoString() string {
	return s.String()
}

func (s *CreateDashboardResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateDashboardResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateDashboardResponse) GetBody() *CreateDashboardResponseBody {
	return s.Body
}

func (s *CreateDashboardResponse) SetHeaders(v map[string]*string) *CreateDashboardResponse {
	s.Headers = v
	return s
}

func (s *CreateDashboardResponse) SetStatusCode(v int32) *CreateDashboardResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateDashboardResponse) SetBody(v *CreateDashboardResponseBody) *CreateDashboardResponse {
	s.Body = v
	return s
}

func (s *CreateDashboardResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
