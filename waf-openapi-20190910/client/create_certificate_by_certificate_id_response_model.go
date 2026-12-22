// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCertificateByCertificateIdResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateCertificateByCertificateIdResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateCertificateByCertificateIdResponse
	GetStatusCode() *int32
	SetBody(v *CreateCertificateByCertificateIdResponseBody) *CreateCertificateByCertificateIdResponse
	GetBody() *CreateCertificateByCertificateIdResponseBody
}

type CreateCertificateByCertificateIdResponse struct {
	Headers    map[string]*string                            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateCertificateByCertificateIdResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateCertificateByCertificateIdResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateCertificateByCertificateIdResponse) GoString() string {
	return s.String()
}

func (s *CreateCertificateByCertificateIdResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateCertificateByCertificateIdResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateCertificateByCertificateIdResponse) GetBody() *CreateCertificateByCertificateIdResponseBody {
	return s.Body
}

func (s *CreateCertificateByCertificateIdResponse) SetHeaders(v map[string]*string) *CreateCertificateByCertificateIdResponse {
	s.Headers = v
	return s
}

func (s *CreateCertificateByCertificateIdResponse) SetStatusCode(v int32) *CreateCertificateByCertificateIdResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateCertificateByCertificateIdResponse) SetBody(v *CreateCertificateByCertificateIdResponseBody) *CreateCertificateByCertificateIdResponse {
	s.Body = v
	return s
}

func (s *CreateCertificateByCertificateIdResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
