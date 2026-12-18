// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDashboardResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteDashboardResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteDashboardResponse
	GetStatusCode() *int32
	SetBody(v *DeleteDashboardResponseBody) *DeleteDashboardResponse
	GetBody() *DeleteDashboardResponseBody
}

type DeleteDashboardResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteDashboardResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteDashboardResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteDashboardResponse) GoString() string {
	return s.String()
}

func (s *DeleteDashboardResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteDashboardResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteDashboardResponse) GetBody() *DeleteDashboardResponseBody {
	return s.Body
}

func (s *DeleteDashboardResponse) SetHeaders(v map[string]*string) *DeleteDashboardResponse {
	s.Headers = v
	return s
}

func (s *DeleteDashboardResponse) SetStatusCode(v int32) *DeleteDashboardResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteDashboardResponse) SetBody(v *DeleteDashboardResponseBody) *DeleteDashboardResponse {
	s.Body = v
	return s
}

func (s *DeleteDashboardResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
