// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAuditDataFreshnessResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeAuditDataFreshnessResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeAuditDataFreshnessResponse
	GetStatusCode() *int32
	SetBody(v *DescribeAuditDataFreshnessResponseBody) *DescribeAuditDataFreshnessResponse
	GetBody() *DescribeAuditDataFreshnessResponseBody
}

type DescribeAuditDataFreshnessResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeAuditDataFreshnessResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeAuditDataFreshnessResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeAuditDataFreshnessResponse) GoString() string {
	return s.String()
}

func (s *DescribeAuditDataFreshnessResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeAuditDataFreshnessResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeAuditDataFreshnessResponse) GetBody() *DescribeAuditDataFreshnessResponseBody {
	return s.Body
}

func (s *DescribeAuditDataFreshnessResponse) SetHeaders(v map[string]*string) *DescribeAuditDataFreshnessResponse {
	s.Headers = v
	return s
}

func (s *DescribeAuditDataFreshnessResponse) SetStatusCode(v int32) *DescribeAuditDataFreshnessResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeAuditDataFreshnessResponse) SetBody(v *DescribeAuditDataFreshnessResponseBody) *DescribeAuditDataFreshnessResponse {
	s.Body = v
	return s
}

func (s *DescribeAuditDataFreshnessResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
