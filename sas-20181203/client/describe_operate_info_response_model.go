// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeOperateInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeOperateInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeOperateInfoResponse
	GetStatusCode() *int32
	SetBody(v *DescribeOperateInfoResponseBody) *DescribeOperateInfoResponse
	GetBody() *DescribeOperateInfoResponseBody
}

type DescribeOperateInfoResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeOperateInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeOperateInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeOperateInfoResponse) GoString() string {
	return s.String()
}

func (s *DescribeOperateInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeOperateInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeOperateInfoResponse) GetBody() *DescribeOperateInfoResponseBody {
	return s.Body
}

func (s *DescribeOperateInfoResponse) SetHeaders(v map[string]*string) *DescribeOperateInfoResponse {
	s.Headers = v
	return s
}

func (s *DescribeOperateInfoResponse) SetStatusCode(v int32) *DescribeOperateInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeOperateInfoResponse) SetBody(v *DescribeOperateInfoResponseBody) *DescribeOperateInfoResponse {
	s.Body = v
	return s
}

func (s *DescribeOperateInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
