// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeStorageBundlesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeStorageBundlesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeStorageBundlesResponse
	GetStatusCode() *int32
	SetBody(v *DescribeStorageBundlesResponseBody) *DescribeStorageBundlesResponse
	GetBody() *DescribeStorageBundlesResponseBody
}

type DescribeStorageBundlesResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeStorageBundlesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeStorageBundlesResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeStorageBundlesResponse) GoString() string {
	return s.String()
}

func (s *DescribeStorageBundlesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeStorageBundlesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeStorageBundlesResponse) GetBody() *DescribeStorageBundlesResponseBody {
	return s.Body
}

func (s *DescribeStorageBundlesResponse) SetHeaders(v map[string]*string) *DescribeStorageBundlesResponse {
	s.Headers = v
	return s
}

func (s *DescribeStorageBundlesResponse) SetStatusCode(v int32) *DescribeStorageBundlesResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeStorageBundlesResponse) SetBody(v *DescribeStorageBundlesResponseBody) *DescribeStorageBundlesResponse {
	s.Body = v
	return s
}

func (s *DescribeStorageBundlesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
