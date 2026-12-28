// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVpcForIntranetSyntheticResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeVpcForIntranetSyntheticResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeVpcForIntranetSyntheticResponse
	GetStatusCode() *int32
	SetBody(v *DescribeVpcForIntranetSyntheticResponseBody) *DescribeVpcForIntranetSyntheticResponse
	GetBody() *DescribeVpcForIntranetSyntheticResponseBody
}

type DescribeVpcForIntranetSyntheticResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeVpcForIntranetSyntheticResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeVpcForIntranetSyntheticResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeVpcForIntranetSyntheticResponse) GoString() string {
	return s.String()
}

func (s *DescribeVpcForIntranetSyntheticResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeVpcForIntranetSyntheticResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeVpcForIntranetSyntheticResponse) GetBody() *DescribeVpcForIntranetSyntheticResponseBody {
	return s.Body
}

func (s *DescribeVpcForIntranetSyntheticResponse) SetHeaders(v map[string]*string) *DescribeVpcForIntranetSyntheticResponse {
	s.Headers = v
	return s
}

func (s *DescribeVpcForIntranetSyntheticResponse) SetStatusCode(v int32) *DescribeVpcForIntranetSyntheticResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeVpcForIntranetSyntheticResponse) SetBody(v *DescribeVpcForIntranetSyntheticResponseBody) *DescribeVpcForIntranetSyntheticResponse {
	s.Body = v
	return s
}

func (s *DescribeVpcForIntranetSyntheticResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
