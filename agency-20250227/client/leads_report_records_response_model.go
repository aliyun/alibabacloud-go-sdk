// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLeadsReportRecordsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *LeadsReportRecordsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *LeadsReportRecordsResponse
	GetStatusCode() *int32
	SetBody(v *LeadsReportRecordsResponseBody) *LeadsReportRecordsResponse
	GetBody() *LeadsReportRecordsResponseBody
}

type LeadsReportRecordsResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *LeadsReportRecordsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s LeadsReportRecordsResponse) String() string {
	return dara.Prettify(s)
}

func (s LeadsReportRecordsResponse) GoString() string {
	return s.String()
}

func (s *LeadsReportRecordsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *LeadsReportRecordsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *LeadsReportRecordsResponse) GetBody() *LeadsReportRecordsResponseBody {
	return s.Body
}

func (s *LeadsReportRecordsResponse) SetHeaders(v map[string]*string) *LeadsReportRecordsResponse {
	s.Headers = v
	return s
}

func (s *LeadsReportRecordsResponse) SetStatusCode(v int32) *LeadsReportRecordsResponse {
	s.StatusCode = &v
	return s
}

func (s *LeadsReportRecordsResponse) SetBody(v *LeadsReportRecordsResponseBody) *LeadsReportRecordsResponse {
	s.Body = v
	return s
}

func (s *LeadsReportRecordsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
