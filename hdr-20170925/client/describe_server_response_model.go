// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeServerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeServerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeServerResponse
	GetStatusCode() *int32
	SetBody(v *DescribeServerResponseBody) *DescribeServerResponse
	GetBody() *DescribeServerResponseBody
}

type DescribeServerResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeServerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeServerResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeServerResponse) GoString() string {
	return s.String()
}

func (s *DescribeServerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeServerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeServerResponse) GetBody() *DescribeServerResponseBody {
	return s.Body
}

func (s *DescribeServerResponse) SetHeaders(v map[string]*string) *DescribeServerResponse {
	s.Headers = v
	return s
}

func (s *DescribeServerResponse) SetStatusCode(v int32) *DescribeServerResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeServerResponse) SetBody(v *DescribeServerResponseBody) *DescribeServerResponse {
	s.Body = v
	return s
}

func (s *DescribeServerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
