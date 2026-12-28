// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeIntelligentGuardTaskInstanceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeIntelligentGuardTaskInstanceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeIntelligentGuardTaskInstanceResponse
	GetStatusCode() *int32
	SetBody(v *DescribeIntelligentGuardTaskInstanceResponseBody) *DescribeIntelligentGuardTaskInstanceResponse
	GetBody() *DescribeIntelligentGuardTaskInstanceResponseBody
}

type DescribeIntelligentGuardTaskInstanceResponse struct {
	Headers    map[string]*string                                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeIntelligentGuardTaskInstanceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeIntelligentGuardTaskInstanceResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeIntelligentGuardTaskInstanceResponse) GoString() string {
	return s.String()
}

func (s *DescribeIntelligentGuardTaskInstanceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeIntelligentGuardTaskInstanceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeIntelligentGuardTaskInstanceResponse) GetBody() *DescribeIntelligentGuardTaskInstanceResponseBody {
	return s.Body
}

func (s *DescribeIntelligentGuardTaskInstanceResponse) SetHeaders(v map[string]*string) *DescribeIntelligentGuardTaskInstanceResponse {
	s.Headers = v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceResponse) SetStatusCode(v int32) *DescribeIntelligentGuardTaskInstanceResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceResponse) SetBody(v *DescribeIntelligentGuardTaskInstanceResponseBody) *DescribeIntelligentGuardTaskInstanceResponse {
	s.Body = v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
