// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCustomerReportListResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetCustomerReportListResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetCustomerReportListResponse
	GetStatusCode() *int32
	SetBody(v *GetCustomerReportListResponseBody) *GetCustomerReportListResponse
	GetBody() *GetCustomerReportListResponseBody
}

type GetCustomerReportListResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetCustomerReportListResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetCustomerReportListResponse) String() string {
	return dara.Prettify(s)
}

func (s GetCustomerReportListResponse) GoString() string {
	return s.String()
}

func (s *GetCustomerReportListResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetCustomerReportListResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetCustomerReportListResponse) GetBody() *GetCustomerReportListResponseBody {
	return s.Body
}

func (s *GetCustomerReportListResponse) SetHeaders(v map[string]*string) *GetCustomerReportListResponse {
	s.Headers = v
	return s
}

func (s *GetCustomerReportListResponse) SetStatusCode(v int32) *GetCustomerReportListResponse {
	s.StatusCode = &v
	return s
}

func (s *GetCustomerReportListResponse) SetBody(v *GetCustomerReportListResponseBody) *GetCustomerReportListResponse {
	s.Body = v
	return s
}

func (s *GetCustomerReportListResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
