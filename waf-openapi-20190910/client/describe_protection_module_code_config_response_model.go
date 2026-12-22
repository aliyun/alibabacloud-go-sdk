// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeProtectionModuleCodeConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeProtectionModuleCodeConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeProtectionModuleCodeConfigResponse
	GetStatusCode() *int32
	SetBody(v *DescribeProtectionModuleCodeConfigResponseBody) *DescribeProtectionModuleCodeConfigResponse
	GetBody() *DescribeProtectionModuleCodeConfigResponseBody
}

type DescribeProtectionModuleCodeConfigResponse struct {
	Headers    map[string]*string                              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeProtectionModuleCodeConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeProtectionModuleCodeConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionModuleCodeConfigResponse) GoString() string {
	return s.String()
}

func (s *DescribeProtectionModuleCodeConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeProtectionModuleCodeConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeProtectionModuleCodeConfigResponse) GetBody() *DescribeProtectionModuleCodeConfigResponseBody {
	return s.Body
}

func (s *DescribeProtectionModuleCodeConfigResponse) SetHeaders(v map[string]*string) *DescribeProtectionModuleCodeConfigResponse {
	s.Headers = v
	return s
}

func (s *DescribeProtectionModuleCodeConfigResponse) SetStatusCode(v int32) *DescribeProtectionModuleCodeConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeProtectionModuleCodeConfigResponse) SetBody(v *DescribeProtectionModuleCodeConfigResponseBody) *DescribeProtectionModuleCodeConfigResponse {
	s.Body = v
	return s
}

func (s *DescribeProtectionModuleCodeConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
