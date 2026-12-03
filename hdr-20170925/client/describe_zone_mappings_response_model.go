// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeZoneMappingsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeZoneMappingsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeZoneMappingsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeZoneMappingsResponseBody) *DescribeZoneMappingsResponse
	GetBody() *DescribeZoneMappingsResponseBody
}

type DescribeZoneMappingsResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeZoneMappingsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeZoneMappingsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeZoneMappingsResponse) GoString() string {
	return s.String()
}

func (s *DescribeZoneMappingsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeZoneMappingsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeZoneMappingsResponse) GetBody() *DescribeZoneMappingsResponseBody {
	return s.Body
}

func (s *DescribeZoneMappingsResponse) SetHeaders(v map[string]*string) *DescribeZoneMappingsResponse {
	s.Headers = v
	return s
}

func (s *DescribeZoneMappingsResponse) SetStatusCode(v int32) *DescribeZoneMappingsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeZoneMappingsResponse) SetBody(v *DescribeZoneMappingsResponseBody) *DescribeZoneMappingsResponse {
	s.Body = v
	return s
}

func (s *DescribeZoneMappingsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
