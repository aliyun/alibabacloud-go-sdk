// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCertificatesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeCertificatesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeCertificatesResponse
	GetStatusCode() *int32
	SetBody(v *DescribeCertificatesResponseBody) *DescribeCertificatesResponse
	GetBody() *DescribeCertificatesResponseBody
}

type DescribeCertificatesResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeCertificatesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeCertificatesResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeCertificatesResponse) GoString() string {
	return s.String()
}

func (s *DescribeCertificatesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeCertificatesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeCertificatesResponse) GetBody() *DescribeCertificatesResponseBody {
	return s.Body
}

func (s *DescribeCertificatesResponse) SetHeaders(v map[string]*string) *DescribeCertificatesResponse {
	s.Headers = v
	return s
}

func (s *DescribeCertificatesResponse) SetStatusCode(v int32) *DescribeCertificatesResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeCertificatesResponse) SetBody(v *DescribeCertificatesResponseBody) *DescribeCertificatesResponse {
	s.Body = v
	return s
}

func (s *DescribeCertificatesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
