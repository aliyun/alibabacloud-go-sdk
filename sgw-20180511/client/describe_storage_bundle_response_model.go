// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeStorageBundleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeStorageBundleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeStorageBundleResponse
	GetStatusCode() *int32
	SetBody(v *DescribeStorageBundleResponseBody) *DescribeStorageBundleResponse
	GetBody() *DescribeStorageBundleResponseBody
}

type DescribeStorageBundleResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeStorageBundleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeStorageBundleResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeStorageBundleResponse) GoString() string {
	return s.String()
}

func (s *DescribeStorageBundleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeStorageBundleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeStorageBundleResponse) GetBody() *DescribeStorageBundleResponseBody {
	return s.Body
}

func (s *DescribeStorageBundleResponse) SetHeaders(v map[string]*string) *DescribeStorageBundleResponse {
	s.Headers = v
	return s
}

func (s *DescribeStorageBundleResponse) SetStatusCode(v int32) *DescribeStorageBundleResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeStorageBundleResponse) SetBody(v *DescribeStorageBundleResponseBody) *DescribeStorageBundleResponse {
	s.Body = v
	return s
}

func (s *DescribeStorageBundleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
