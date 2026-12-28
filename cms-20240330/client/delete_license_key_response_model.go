// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteLicenseKeyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteLicenseKeyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteLicenseKeyResponse
	GetStatusCode() *int32
	SetBody(v *DeleteLicenseKeyResponseBody) *DeleteLicenseKeyResponse
	GetBody() *DeleteLicenseKeyResponseBody
}

type DeleteLicenseKeyResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteLicenseKeyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteLicenseKeyResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteLicenseKeyResponse) GoString() string {
	return s.String()
}

func (s *DeleteLicenseKeyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteLicenseKeyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteLicenseKeyResponse) GetBody() *DeleteLicenseKeyResponseBody {
	return s.Body
}

func (s *DeleteLicenseKeyResponse) SetHeaders(v map[string]*string) *DeleteLicenseKeyResponse {
	s.Headers = v
	return s
}

func (s *DeleteLicenseKeyResponse) SetStatusCode(v int32) *DeleteLicenseKeyResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteLicenseKeyResponse) SetBody(v *DeleteLicenseKeyResponseBody) *DeleteLicenseKeyResponse {
	s.Body = v
	return s
}

func (s *DeleteLicenseKeyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
