// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAuditLogExportResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeAuditLogExportResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeAuditLogExportResponse
	GetStatusCode() *int32
	SetBody(v *DescribeAuditLogExportResponseBody) *DescribeAuditLogExportResponse
	GetBody() *DescribeAuditLogExportResponseBody
}

type DescribeAuditLogExportResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeAuditLogExportResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeAuditLogExportResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeAuditLogExportResponse) GoString() string {
	return s.String()
}

func (s *DescribeAuditLogExportResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeAuditLogExportResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeAuditLogExportResponse) GetBody() *DescribeAuditLogExportResponseBody {
	return s.Body
}

func (s *DescribeAuditLogExportResponse) SetHeaders(v map[string]*string) *DescribeAuditLogExportResponse {
	s.Headers = v
	return s
}

func (s *DescribeAuditLogExportResponse) SetStatusCode(v int32) *DescribeAuditLogExportResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeAuditLogExportResponse) SetBody(v *DescribeAuditLogExportResponseBody) *DescribeAuditLogExportResponse {
	s.Body = v
	return s
}

func (s *DescribeAuditLogExportResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
