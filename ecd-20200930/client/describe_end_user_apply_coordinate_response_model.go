// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeEndUserApplyCoordinateResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeEndUserApplyCoordinateResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeEndUserApplyCoordinateResponse
	GetStatusCode() *int32
	SetBody(v *DescribeEndUserApplyCoordinateResponseBody) *DescribeEndUserApplyCoordinateResponse
	GetBody() *DescribeEndUserApplyCoordinateResponseBody
}

type DescribeEndUserApplyCoordinateResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeEndUserApplyCoordinateResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeEndUserApplyCoordinateResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeEndUserApplyCoordinateResponse) GoString() string {
	return s.String()
}

func (s *DescribeEndUserApplyCoordinateResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeEndUserApplyCoordinateResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeEndUserApplyCoordinateResponse) GetBody() *DescribeEndUserApplyCoordinateResponseBody {
	return s.Body
}

func (s *DescribeEndUserApplyCoordinateResponse) SetHeaders(v map[string]*string) *DescribeEndUserApplyCoordinateResponse {
	s.Headers = v
	return s
}

func (s *DescribeEndUserApplyCoordinateResponse) SetStatusCode(v int32) *DescribeEndUserApplyCoordinateResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeEndUserApplyCoordinateResponse) SetBody(v *DescribeEndUserApplyCoordinateResponseBody) *DescribeEndUserApplyCoordinateResponse {
	s.Body = v
	return s
}

func (s *DescribeEndUserApplyCoordinateResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
