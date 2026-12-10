// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAuditLogSchemaResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeAuditLogSchemaResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeAuditLogSchemaResponse
	GetStatusCode() *int32
	SetBody(v *DescribeAuditLogSchemaResponseBody) *DescribeAuditLogSchemaResponse
	GetBody() *DescribeAuditLogSchemaResponseBody
}

type DescribeAuditLogSchemaResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeAuditLogSchemaResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeAuditLogSchemaResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeAuditLogSchemaResponse) GoString() string {
	return s.String()
}

func (s *DescribeAuditLogSchemaResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeAuditLogSchemaResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeAuditLogSchemaResponse) GetBody() *DescribeAuditLogSchemaResponseBody {
	return s.Body
}

func (s *DescribeAuditLogSchemaResponse) SetHeaders(v map[string]*string) *DescribeAuditLogSchemaResponse {
	s.Headers = v
	return s
}

func (s *DescribeAuditLogSchemaResponse) SetStatusCode(v int32) *DescribeAuditLogSchemaResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeAuditLogSchemaResponse) SetBody(v *DescribeAuditLogSchemaResponseBody) *DescribeAuditLogSchemaResponse {
	s.Body = v
	return s
}

func (s *DescribeAuditLogSchemaResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
