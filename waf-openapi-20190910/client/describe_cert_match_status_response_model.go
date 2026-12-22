// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCertMatchStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeCertMatchStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeCertMatchStatusResponse
	GetStatusCode() *int32
	SetBody(v *DescribeCertMatchStatusResponseBody) *DescribeCertMatchStatusResponse
	GetBody() *DescribeCertMatchStatusResponseBody
}

type DescribeCertMatchStatusResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeCertMatchStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeCertMatchStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeCertMatchStatusResponse) GoString() string {
	return s.String()
}

func (s *DescribeCertMatchStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeCertMatchStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeCertMatchStatusResponse) GetBody() *DescribeCertMatchStatusResponseBody {
	return s.Body
}

func (s *DescribeCertMatchStatusResponse) SetHeaders(v map[string]*string) *DescribeCertMatchStatusResponse {
	s.Headers = v
	return s
}

func (s *DescribeCertMatchStatusResponse) SetStatusCode(v int32) *DescribeCertMatchStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeCertMatchStatusResponse) SetBody(v *DescribeCertMatchStatusResponseBody) *DescribeCertMatchStatusResponse {
	s.Body = v
	return s
}

func (s *DescribeCertMatchStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
