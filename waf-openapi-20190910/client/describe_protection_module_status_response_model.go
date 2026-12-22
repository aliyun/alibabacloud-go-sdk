// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeProtectionModuleStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeProtectionModuleStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeProtectionModuleStatusResponse
	GetStatusCode() *int32
	SetBody(v *DescribeProtectionModuleStatusResponseBody) *DescribeProtectionModuleStatusResponse
	GetBody() *DescribeProtectionModuleStatusResponseBody
}

type DescribeProtectionModuleStatusResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeProtectionModuleStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeProtectionModuleStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionModuleStatusResponse) GoString() string {
	return s.String()
}

func (s *DescribeProtectionModuleStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeProtectionModuleStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeProtectionModuleStatusResponse) GetBody() *DescribeProtectionModuleStatusResponseBody {
	return s.Body
}

func (s *DescribeProtectionModuleStatusResponse) SetHeaders(v map[string]*string) *DescribeProtectionModuleStatusResponse {
	s.Headers = v
	return s
}

func (s *DescribeProtectionModuleStatusResponse) SetStatusCode(v int32) *DescribeProtectionModuleStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeProtectionModuleStatusResponse) SetBody(v *DescribeProtectionModuleStatusResponseBody) *DescribeProtectionModuleStatusResponse {
	s.Body = v
	return s
}

func (s *DescribeProtectionModuleStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
