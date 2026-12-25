// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeExpressSyncsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeExpressSyncsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeExpressSyncsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeExpressSyncsResponseBody) *DescribeExpressSyncsResponse
	GetBody() *DescribeExpressSyncsResponseBody
}

type DescribeExpressSyncsResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeExpressSyncsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeExpressSyncsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeExpressSyncsResponse) GoString() string {
	return s.String()
}

func (s *DescribeExpressSyncsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeExpressSyncsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeExpressSyncsResponse) GetBody() *DescribeExpressSyncsResponseBody {
	return s.Body
}

func (s *DescribeExpressSyncsResponse) SetHeaders(v map[string]*string) *DescribeExpressSyncsResponse {
	s.Headers = v
	return s
}

func (s *DescribeExpressSyncsResponse) SetStatusCode(v int32) *DescribeExpressSyncsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeExpressSyncsResponse) SetBody(v *DescribeExpressSyncsResponseBody) *DescribeExpressSyncsResponse {
	s.Body = v
	return s
}

func (s *DescribeExpressSyncsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
