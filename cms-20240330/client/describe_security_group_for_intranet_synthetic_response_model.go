// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSecurityGroupForIntranetSyntheticResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeSecurityGroupForIntranetSyntheticResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeSecurityGroupForIntranetSyntheticResponse
	GetStatusCode() *int32
	SetBody(v *DescribeSecurityGroupForIntranetSyntheticResponseBody) *DescribeSecurityGroupForIntranetSyntheticResponse
	GetBody() *DescribeSecurityGroupForIntranetSyntheticResponseBody
}

type DescribeSecurityGroupForIntranetSyntheticResponse struct {
	Headers    map[string]*string                                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeSecurityGroupForIntranetSyntheticResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeSecurityGroupForIntranetSyntheticResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeSecurityGroupForIntranetSyntheticResponse) GoString() string {
	return s.String()
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponse) GetBody() *DescribeSecurityGroupForIntranetSyntheticResponseBody {
	return s.Body
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponse) SetHeaders(v map[string]*string) *DescribeSecurityGroupForIntranetSyntheticResponse {
	s.Headers = v
	return s
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponse) SetStatusCode(v int32) *DescribeSecurityGroupForIntranetSyntheticResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponse) SetBody(v *DescribeSecurityGroupForIntranetSyntheticResponseBody) *DescribeSecurityGroupForIntranetSyntheticResponse {
	s.Body = v
	return s
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
