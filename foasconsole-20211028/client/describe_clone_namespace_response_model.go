// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCloneNamespaceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeCloneNamespaceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeCloneNamespaceResponse
	GetStatusCode() *int32
	SetBody(v *DescribeCloneNamespaceResponseBody) *DescribeCloneNamespaceResponse
	GetBody() *DescribeCloneNamespaceResponseBody
}

type DescribeCloneNamespaceResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeCloneNamespaceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeCloneNamespaceResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeCloneNamespaceResponse) GoString() string {
	return s.String()
}

func (s *DescribeCloneNamespaceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeCloneNamespaceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeCloneNamespaceResponse) GetBody() *DescribeCloneNamespaceResponseBody {
	return s.Body
}

func (s *DescribeCloneNamespaceResponse) SetHeaders(v map[string]*string) *DescribeCloneNamespaceResponse {
	s.Headers = v
	return s
}

func (s *DescribeCloneNamespaceResponse) SetStatusCode(v int32) *DescribeCloneNamespaceResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeCloneNamespaceResponse) SetBody(v *DescribeCloneNamespaceResponseBody) *DescribeCloneNamespaceResponse {
	s.Body = v
	return s
}

func (s *DescribeCloneNamespaceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
