// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVswitchForIntranetSyntheticResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeVswitchForIntranetSyntheticResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeVswitchForIntranetSyntheticResponse
	GetStatusCode() *int32
	SetBody(v *DescribeVswitchForIntranetSyntheticResponseBody) *DescribeVswitchForIntranetSyntheticResponse
	GetBody() *DescribeVswitchForIntranetSyntheticResponseBody
}

type DescribeVswitchForIntranetSyntheticResponse struct {
	Headers    map[string]*string                               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeVswitchForIntranetSyntheticResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeVswitchForIntranetSyntheticResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeVswitchForIntranetSyntheticResponse) GoString() string {
	return s.String()
}

func (s *DescribeVswitchForIntranetSyntheticResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeVswitchForIntranetSyntheticResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeVswitchForIntranetSyntheticResponse) GetBody() *DescribeVswitchForIntranetSyntheticResponseBody {
	return s.Body
}

func (s *DescribeVswitchForIntranetSyntheticResponse) SetHeaders(v map[string]*string) *DescribeVswitchForIntranetSyntheticResponse {
	s.Headers = v
	return s
}

func (s *DescribeVswitchForIntranetSyntheticResponse) SetStatusCode(v int32) *DescribeVswitchForIntranetSyntheticResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeVswitchForIntranetSyntheticResponse) SetBody(v *DescribeVswitchForIntranetSyntheticResponseBody) *DescribeVswitchForIntranetSyntheticResponse {
	s.Body = v
	return s
}

func (s *DescribeVswitchForIntranetSyntheticResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
