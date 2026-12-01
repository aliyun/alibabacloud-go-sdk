// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSearchServerlessConfResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeSearchServerlessConfResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeSearchServerlessConfResponse
	GetStatusCode() *int32
	SetBody(v *DescribeSearchServerlessConfResponseBody) *DescribeSearchServerlessConfResponse
	GetBody() *DescribeSearchServerlessConfResponseBody
}

type DescribeSearchServerlessConfResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeSearchServerlessConfResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeSearchServerlessConfResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeSearchServerlessConfResponse) GoString() string {
	return s.String()
}

func (s *DescribeSearchServerlessConfResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeSearchServerlessConfResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeSearchServerlessConfResponse) GetBody() *DescribeSearchServerlessConfResponseBody {
	return s.Body
}

func (s *DescribeSearchServerlessConfResponse) SetHeaders(v map[string]*string) *DescribeSearchServerlessConfResponse {
	s.Headers = v
	return s
}

func (s *DescribeSearchServerlessConfResponse) SetStatusCode(v int32) *DescribeSearchServerlessConfResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeSearchServerlessConfResponse) SetBody(v *DescribeSearchServerlessConfResponseBody) *DescribeSearchServerlessConfResponse {
	s.Body = v
	return s
}

func (s *DescribeSearchServerlessConfResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
