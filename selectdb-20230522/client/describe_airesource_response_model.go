// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAIResourceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeAIResourceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeAIResourceResponse
	GetStatusCode() *int32
	SetBody(v *DescribeAIResourceResponseBody) *DescribeAIResourceResponse
	GetBody() *DescribeAIResourceResponseBody
}

type DescribeAIResourceResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeAIResourceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeAIResourceResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIResourceResponse) GoString() string {
	return s.String()
}

func (s *DescribeAIResourceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeAIResourceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeAIResourceResponse) GetBody() *DescribeAIResourceResponseBody {
	return s.Body
}

func (s *DescribeAIResourceResponse) SetHeaders(v map[string]*string) *DescribeAIResourceResponse {
	s.Headers = v
	return s
}

func (s *DescribeAIResourceResponse) SetStatusCode(v int32) *DescribeAIResourceResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeAIResourceResponse) SetBody(v *DescribeAIResourceResponseBody) *DescribeAIResourceResponse {
	s.Body = v
	return s
}

func (s *DescribeAIResourceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
