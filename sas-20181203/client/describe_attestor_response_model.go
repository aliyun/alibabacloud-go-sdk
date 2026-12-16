// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAttestorResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeAttestorResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeAttestorResponse
	GetStatusCode() *int32
	SetBody(v *DescribeAttestorResponseBody) *DescribeAttestorResponse
	GetBody() *DescribeAttestorResponseBody
}

type DescribeAttestorResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeAttestorResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeAttestorResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeAttestorResponse) GoString() string {
	return s.String()
}

func (s *DescribeAttestorResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeAttestorResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeAttestorResponse) GetBody() *DescribeAttestorResponseBody {
	return s.Body
}

func (s *DescribeAttestorResponse) SetHeaders(v map[string]*string) *DescribeAttestorResponse {
	s.Headers = v
	return s
}

func (s *DescribeAttestorResponse) SetStatusCode(v int32) *DescribeAttestorResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeAttestorResponse) SetBody(v *DescribeAttestorResponseBody) *DescribeAttestorResponse {
	s.Body = v
	return s
}

func (s *DescribeAttestorResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
