// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeProtectionModuleRulesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeProtectionModuleRulesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeProtectionModuleRulesResponse
	GetStatusCode() *int32
	SetBody(v *DescribeProtectionModuleRulesResponseBody) *DescribeProtectionModuleRulesResponse
	GetBody() *DescribeProtectionModuleRulesResponseBody
}

type DescribeProtectionModuleRulesResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeProtectionModuleRulesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeProtectionModuleRulesResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionModuleRulesResponse) GoString() string {
	return s.String()
}

func (s *DescribeProtectionModuleRulesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeProtectionModuleRulesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeProtectionModuleRulesResponse) GetBody() *DescribeProtectionModuleRulesResponseBody {
	return s.Body
}

func (s *DescribeProtectionModuleRulesResponse) SetHeaders(v map[string]*string) *DescribeProtectionModuleRulesResponse {
	s.Headers = v
	return s
}

func (s *DescribeProtectionModuleRulesResponse) SetStatusCode(v int32) *DescribeProtectionModuleRulesResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeProtectionModuleRulesResponse) SetBody(v *DescribeProtectionModuleRulesResponseBody) *DescribeProtectionModuleRulesResponse {
	s.Body = v
	return s
}

func (s *DescribeProtectionModuleRulesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
