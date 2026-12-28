// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLicenseKeysResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListLicenseKeysResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListLicenseKeysResponse
	GetStatusCode() *int32
	SetBody(v *ListLicenseKeysResponseBody) *ListLicenseKeysResponse
	GetBody() *ListLicenseKeysResponseBody
}

type ListLicenseKeysResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListLicenseKeysResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListLicenseKeysResponse) String() string {
	return dara.Prettify(s)
}

func (s ListLicenseKeysResponse) GoString() string {
	return s.String()
}

func (s *ListLicenseKeysResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListLicenseKeysResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListLicenseKeysResponse) GetBody() *ListLicenseKeysResponseBody {
	return s.Body
}

func (s *ListLicenseKeysResponse) SetHeaders(v map[string]*string) *ListLicenseKeysResponse {
	s.Headers = v
	return s
}

func (s *ListLicenseKeysResponse) SetStatusCode(v int32) *ListLicenseKeysResponse {
	s.StatusCode = &v
	return s
}

func (s *ListLicenseKeysResponse) SetBody(v *ListLicenseKeysResponseBody) *ListLicenseKeysResponse {
	s.Body = v
	return s
}

func (s *ListLicenseKeysResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
