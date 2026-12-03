// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeNetworkMappingsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeNetworkMappingsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeNetworkMappingsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeNetworkMappingsResponseBody) *DescribeNetworkMappingsResponse
	GetBody() *DescribeNetworkMappingsResponseBody
}

type DescribeNetworkMappingsResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeNetworkMappingsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeNetworkMappingsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeNetworkMappingsResponse) GoString() string {
	return s.String()
}

func (s *DescribeNetworkMappingsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeNetworkMappingsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeNetworkMappingsResponse) GetBody() *DescribeNetworkMappingsResponseBody {
	return s.Body
}

func (s *DescribeNetworkMappingsResponse) SetHeaders(v map[string]*string) *DescribeNetworkMappingsResponse {
	s.Headers = v
	return s
}

func (s *DescribeNetworkMappingsResponse) SetStatusCode(v int32) *DescribeNetworkMappingsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeNetworkMappingsResponse) SetBody(v *DescribeNetworkMappingsResponseBody) *DescribeNetworkMappingsResponse {
	s.Body = v
	return s
}

func (s *DescribeNetworkMappingsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
