// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeIntelligentAuditConfigsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeIntelligentAuditConfigsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeIntelligentAuditConfigsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeIntelligentAuditConfigsResponseBody) *DescribeIntelligentAuditConfigsResponse
	GetBody() *DescribeIntelligentAuditConfigsResponseBody
}

type DescribeIntelligentAuditConfigsResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeIntelligentAuditConfigsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeIntelligentAuditConfigsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeIntelligentAuditConfigsResponse) GoString() string {
	return s.String()
}

func (s *DescribeIntelligentAuditConfigsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeIntelligentAuditConfigsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeIntelligentAuditConfigsResponse) GetBody() *DescribeIntelligentAuditConfigsResponseBody {
	return s.Body
}

func (s *DescribeIntelligentAuditConfigsResponse) SetHeaders(v map[string]*string) *DescribeIntelligentAuditConfigsResponse {
	s.Headers = v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponse) SetStatusCode(v int32) *DescribeIntelligentAuditConfigsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponse) SetBody(v *DescribeIntelligentAuditConfigsResponseBody) *DescribeIntelligentAuditConfigsResponse {
	s.Body = v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
