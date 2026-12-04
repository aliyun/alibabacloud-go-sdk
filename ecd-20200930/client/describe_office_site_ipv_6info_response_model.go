// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeOfficeSiteIpv6InfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeOfficeSiteIpv6InfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeOfficeSiteIpv6InfoResponse
	GetStatusCode() *int32
	SetBody(v *DescribeOfficeSiteIpv6InfoResponseBody) *DescribeOfficeSiteIpv6InfoResponse
	GetBody() *DescribeOfficeSiteIpv6InfoResponseBody
}

type DescribeOfficeSiteIpv6InfoResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeOfficeSiteIpv6InfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeOfficeSiteIpv6InfoResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeOfficeSiteIpv6InfoResponse) GoString() string {
	return s.String()
}

func (s *DescribeOfficeSiteIpv6InfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeOfficeSiteIpv6InfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeOfficeSiteIpv6InfoResponse) GetBody() *DescribeOfficeSiteIpv6InfoResponseBody {
	return s.Body
}

func (s *DescribeOfficeSiteIpv6InfoResponse) SetHeaders(v map[string]*string) *DescribeOfficeSiteIpv6InfoResponse {
	s.Headers = v
	return s
}

func (s *DescribeOfficeSiteIpv6InfoResponse) SetStatusCode(v int32) *DescribeOfficeSiteIpv6InfoResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeOfficeSiteIpv6InfoResponse) SetBody(v *DescribeOfficeSiteIpv6InfoResponseBody) *DescribeOfficeSiteIpv6InfoResponse {
	s.Body = v
	return s
}

func (s *DescribeOfficeSiteIpv6InfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
