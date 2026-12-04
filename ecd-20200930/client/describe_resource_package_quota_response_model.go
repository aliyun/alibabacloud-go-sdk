// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeResourcePackageQuotaResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeResourcePackageQuotaResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeResourcePackageQuotaResponse
	GetStatusCode() *int32
	SetBody(v *DescribeResourcePackageQuotaResponseBody) *DescribeResourcePackageQuotaResponse
	GetBody() *DescribeResourcePackageQuotaResponseBody
}

type DescribeResourcePackageQuotaResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeResourcePackageQuotaResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeResourcePackageQuotaResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeResourcePackageQuotaResponse) GoString() string {
	return s.String()
}

func (s *DescribeResourcePackageQuotaResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeResourcePackageQuotaResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeResourcePackageQuotaResponse) GetBody() *DescribeResourcePackageQuotaResponseBody {
	return s.Body
}

func (s *DescribeResourcePackageQuotaResponse) SetHeaders(v map[string]*string) *DescribeResourcePackageQuotaResponse {
	s.Headers = v
	return s
}

func (s *DescribeResourcePackageQuotaResponse) SetStatusCode(v int32) *DescribeResourcePackageQuotaResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeResourcePackageQuotaResponse) SetBody(v *DescribeResourcePackageQuotaResponseBody) *DescribeResourcePackageQuotaResponse {
	s.Body = v
	return s
}

func (s *DescribeResourcePackageQuotaResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
