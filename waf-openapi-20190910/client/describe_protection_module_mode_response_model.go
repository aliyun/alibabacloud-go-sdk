// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeProtectionModuleModeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeProtectionModuleModeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeProtectionModuleModeResponse
	GetStatusCode() *int32
	SetBody(v *DescribeProtectionModuleModeResponseBody) *DescribeProtectionModuleModeResponse
	GetBody() *DescribeProtectionModuleModeResponseBody
}

type DescribeProtectionModuleModeResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeProtectionModuleModeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeProtectionModuleModeResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionModuleModeResponse) GoString() string {
	return s.String()
}

func (s *DescribeProtectionModuleModeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeProtectionModuleModeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeProtectionModuleModeResponse) GetBody() *DescribeProtectionModuleModeResponseBody {
	return s.Body
}

func (s *DescribeProtectionModuleModeResponse) SetHeaders(v map[string]*string) *DescribeProtectionModuleModeResponse {
	s.Headers = v
	return s
}

func (s *DescribeProtectionModuleModeResponse) SetStatusCode(v int32) *DescribeProtectionModuleModeResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeProtectionModuleModeResponse) SetBody(v *DescribeProtectionModuleModeResponseBody) *DescribeProtectionModuleModeResponse {
	s.Body = v
	return s
}

func (s *DescribeProtectionModuleModeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
