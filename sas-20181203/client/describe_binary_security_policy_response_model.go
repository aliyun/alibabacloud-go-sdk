// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeBinarySecurityPolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeBinarySecurityPolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeBinarySecurityPolicyResponse
	GetStatusCode() *int32
	SetBody(v *DescribeBinarySecurityPolicyResponseBody) *DescribeBinarySecurityPolicyResponse
	GetBody() *DescribeBinarySecurityPolicyResponseBody
}

type DescribeBinarySecurityPolicyResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeBinarySecurityPolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeBinarySecurityPolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeBinarySecurityPolicyResponse) GoString() string {
	return s.String()
}

func (s *DescribeBinarySecurityPolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeBinarySecurityPolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeBinarySecurityPolicyResponse) GetBody() *DescribeBinarySecurityPolicyResponseBody {
	return s.Body
}

func (s *DescribeBinarySecurityPolicyResponse) SetHeaders(v map[string]*string) *DescribeBinarySecurityPolicyResponse {
	s.Headers = v
	return s
}

func (s *DescribeBinarySecurityPolicyResponse) SetStatusCode(v int32) *DescribeBinarySecurityPolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeBinarySecurityPolicyResponse) SetBody(v *DescribeBinarySecurityPolicyResponseBody) *DescribeBinarySecurityPolicyResponse {
	s.Body = v
	return s
}

func (s *DescribeBinarySecurityPolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
