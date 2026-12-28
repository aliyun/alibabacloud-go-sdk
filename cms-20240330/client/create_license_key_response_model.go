// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLicenseKeyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateLicenseKeyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateLicenseKeyResponse
	GetStatusCode() *int32
	SetBody(v *CreateLicenseKeyResponseBody) *CreateLicenseKeyResponse
	GetBody() *CreateLicenseKeyResponseBody
}

type CreateLicenseKeyResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateLicenseKeyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateLicenseKeyResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateLicenseKeyResponse) GoString() string {
	return s.String()
}

func (s *CreateLicenseKeyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateLicenseKeyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateLicenseKeyResponse) GetBody() *CreateLicenseKeyResponseBody {
	return s.Body
}

func (s *CreateLicenseKeyResponse) SetHeaders(v map[string]*string) *CreateLicenseKeyResponse {
	s.Headers = v
	return s
}

func (s *CreateLicenseKeyResponse) SetStatusCode(v int32) *CreateLicenseKeyResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateLicenseKeyResponse) SetBody(v *CreateLicenseKeyResponseBody) *CreateLicenseKeyResponse {
	s.Body = v
	return s
}

func (s *CreateLicenseKeyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
