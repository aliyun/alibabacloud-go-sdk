// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpGetDataDashboardResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SddpGetDataDashboardResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SddpGetDataDashboardResponse
	GetStatusCode() *int32
	SetBody(v *SddpGetDataDashboardResponseBody) *SddpGetDataDashboardResponse
	GetBody() *SddpGetDataDashboardResponseBody
}

type SddpGetDataDashboardResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SddpGetDataDashboardResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SddpGetDataDashboardResponse) String() string {
	return dara.Prettify(s)
}

func (s SddpGetDataDashboardResponse) GoString() string {
	return s.String()
}

func (s *SddpGetDataDashboardResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SddpGetDataDashboardResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SddpGetDataDashboardResponse) GetBody() *SddpGetDataDashboardResponseBody {
	return s.Body
}

func (s *SddpGetDataDashboardResponse) SetHeaders(v map[string]*string) *SddpGetDataDashboardResponse {
	s.Headers = v
	return s
}

func (s *SddpGetDataDashboardResponse) SetStatusCode(v int32) *SddpGetDataDashboardResponse {
	s.StatusCode = &v
	return s
}

func (s *SddpGetDataDashboardResponse) SetBody(v *SddpGetDataDashboardResponseBody) *SddpGetDataDashboardResponse {
	s.Body = v
	return s
}

func (s *SddpGetDataDashboardResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
