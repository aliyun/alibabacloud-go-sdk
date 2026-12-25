// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayCachesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeGatewayCachesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeGatewayCachesResponse
	GetStatusCode() *int32
	SetBody(v *DescribeGatewayCachesResponseBody) *DescribeGatewayCachesResponse
	GetBody() *DescribeGatewayCachesResponseBody
}

type DescribeGatewayCachesResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeGatewayCachesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeGatewayCachesResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayCachesResponse) GoString() string {
	return s.String()
}

func (s *DescribeGatewayCachesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeGatewayCachesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeGatewayCachesResponse) GetBody() *DescribeGatewayCachesResponseBody {
	return s.Body
}

func (s *DescribeGatewayCachesResponse) SetHeaders(v map[string]*string) *DescribeGatewayCachesResponse {
	s.Headers = v
	return s
}

func (s *DescribeGatewayCachesResponse) SetStatusCode(v int32) *DescribeGatewayCachesResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeGatewayCachesResponse) SetBody(v *DescribeGatewayCachesResponseBody) *DescribeGatewayCachesResponse {
	s.Body = v
	return s
}

func (s *DescribeGatewayCachesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
