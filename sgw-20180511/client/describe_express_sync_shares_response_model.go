// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeExpressSyncSharesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeExpressSyncSharesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeExpressSyncSharesResponse
	GetStatusCode() *int32
	SetBody(v *DescribeExpressSyncSharesResponseBody) *DescribeExpressSyncSharesResponse
	GetBody() *DescribeExpressSyncSharesResponseBody
}

type DescribeExpressSyncSharesResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeExpressSyncSharesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeExpressSyncSharesResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeExpressSyncSharesResponse) GoString() string {
	return s.String()
}

func (s *DescribeExpressSyncSharesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeExpressSyncSharesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeExpressSyncSharesResponse) GetBody() *DescribeExpressSyncSharesResponseBody {
	return s.Body
}

func (s *DescribeExpressSyncSharesResponse) SetHeaders(v map[string]*string) *DescribeExpressSyncSharesResponse {
	s.Headers = v
	return s
}

func (s *DescribeExpressSyncSharesResponse) SetStatusCode(v int32) *DescribeExpressSyncSharesResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeExpressSyncSharesResponse) SetBody(v *DescribeExpressSyncSharesResponseBody) *DescribeExpressSyncSharesResponse {
	s.Body = v
	return s
}

func (s *DescribeExpressSyncSharesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
