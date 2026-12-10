// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAuditStorageUsageResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeAuditStorageUsageResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeAuditStorageUsageResponse
	GetStatusCode() *int32
	SetBody(v *DescribeAuditStorageUsageResponseBody) *DescribeAuditStorageUsageResponse
	GetBody() *DescribeAuditStorageUsageResponseBody
}

type DescribeAuditStorageUsageResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeAuditStorageUsageResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeAuditStorageUsageResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeAuditStorageUsageResponse) GoString() string {
	return s.String()
}

func (s *DescribeAuditStorageUsageResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeAuditStorageUsageResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeAuditStorageUsageResponse) GetBody() *DescribeAuditStorageUsageResponseBody {
	return s.Body
}

func (s *DescribeAuditStorageUsageResponse) SetHeaders(v map[string]*string) *DescribeAuditStorageUsageResponse {
	s.Headers = v
	return s
}

func (s *DescribeAuditStorageUsageResponse) SetStatusCode(v int32) *DescribeAuditStorageUsageResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeAuditStorageUsageResponse) SetBody(v *DescribeAuditStorageUsageResponseBody) *DescribeAuditStorageUsageResponse {
	s.Body = v
	return s
}

func (s *DescribeAuditStorageUsageResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
