// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDataAgentUserPermissionsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeDataAgentUserPermissionsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeDataAgentUserPermissionsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeDataAgentUserPermissionsResponseBody) *DescribeDataAgentUserPermissionsResponse
	GetBody() *DescribeDataAgentUserPermissionsResponseBody
}

type DescribeDataAgentUserPermissionsResponse struct {
	Headers    map[string]*string                            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeDataAgentUserPermissionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeDataAgentUserPermissionsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeDataAgentUserPermissionsResponse) GoString() string {
	return s.String()
}

func (s *DescribeDataAgentUserPermissionsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeDataAgentUserPermissionsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeDataAgentUserPermissionsResponse) GetBody() *DescribeDataAgentUserPermissionsResponseBody {
	return s.Body
}

func (s *DescribeDataAgentUserPermissionsResponse) SetHeaders(v map[string]*string) *DescribeDataAgentUserPermissionsResponse {
	s.Headers = v
	return s
}

func (s *DescribeDataAgentUserPermissionsResponse) SetStatusCode(v int32) *DescribeDataAgentUserPermissionsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeDataAgentUserPermissionsResponse) SetBody(v *DescribeDataAgentUserPermissionsResponseBody) *DescribeDataAgentUserPermissionsResponse {
	s.Body = v
	return s
}

func (s *DescribeDataAgentUserPermissionsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
