// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAutoFixVulListResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeAutoFixVulListResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeAutoFixVulListResponse
	GetStatusCode() *int32
	SetBody(v *DescribeAutoFixVulListResponseBody) *DescribeAutoFixVulListResponse
	GetBody() *DescribeAutoFixVulListResponseBody
}

type DescribeAutoFixVulListResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeAutoFixVulListResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeAutoFixVulListResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeAutoFixVulListResponse) GoString() string {
	return s.String()
}

func (s *DescribeAutoFixVulListResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeAutoFixVulListResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeAutoFixVulListResponse) GetBody() *DescribeAutoFixVulListResponseBody {
	return s.Body
}

func (s *DescribeAutoFixVulListResponse) SetHeaders(v map[string]*string) *DescribeAutoFixVulListResponse {
	s.Headers = v
	return s
}

func (s *DescribeAutoFixVulListResponse) SetStatusCode(v int32) *DescribeAutoFixVulListResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeAutoFixVulListResponse) SetBody(v *DescribeAutoFixVulListResponseBody) *DescribeAutoFixVulListResponse {
	s.Body = v
	return s
}

func (s *DescribeAutoFixVulListResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
