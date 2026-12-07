// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRightsDashboardResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetRightsDashboardResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetRightsDashboardResponse
	GetStatusCode() *int32
	SetBody(v *GetRightsDashboardResponseBody) *GetRightsDashboardResponse
	GetBody() *GetRightsDashboardResponseBody
}

type GetRightsDashboardResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetRightsDashboardResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetRightsDashboardResponse) String() string {
	return dara.Prettify(s)
}

func (s GetRightsDashboardResponse) GoString() string {
	return s.String()
}

func (s *GetRightsDashboardResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetRightsDashboardResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetRightsDashboardResponse) GetBody() *GetRightsDashboardResponseBody {
	return s.Body
}

func (s *GetRightsDashboardResponse) SetHeaders(v map[string]*string) *GetRightsDashboardResponse {
	s.Headers = v
	return s
}

func (s *GetRightsDashboardResponse) SetStatusCode(v int32) *GetRightsDashboardResponse {
	s.StatusCode = &v
	return s
}

func (s *GetRightsDashboardResponse) SetBody(v *GetRightsDashboardResponseBody) *GetRightsDashboardResponse {
	s.Body = v
	return s
}

func (s *GetRightsDashboardResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
