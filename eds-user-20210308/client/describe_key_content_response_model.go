// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeKeyContentResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeKeyContentResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeKeyContentResponse
	GetStatusCode() *int32
	SetBody(v *DescribeKeyContentResponseBody) *DescribeKeyContentResponse
	GetBody() *DescribeKeyContentResponseBody
}

type DescribeKeyContentResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeKeyContentResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeKeyContentResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeKeyContentResponse) GoString() string {
	return s.String()
}

func (s *DescribeKeyContentResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeKeyContentResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeKeyContentResponse) GetBody() *DescribeKeyContentResponseBody {
	return s.Body
}

func (s *DescribeKeyContentResponse) SetHeaders(v map[string]*string) *DescribeKeyContentResponse {
	s.Headers = v
	return s
}

func (s *DescribeKeyContentResponse) SetStatusCode(v int32) *DescribeKeyContentResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeKeyContentResponse) SetBody(v *DescribeKeyContentResponseBody) *DescribeKeyContentResponse {
	s.Body = v
	return s
}

func (s *DescribeKeyContentResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
