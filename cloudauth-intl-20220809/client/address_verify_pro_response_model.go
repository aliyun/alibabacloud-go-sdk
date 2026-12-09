// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddressVerifyProResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AddressVerifyProResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AddressVerifyProResponse
	GetStatusCode() *int32
	SetBody(v *AddressVerifyProResponseBody) *AddressVerifyProResponse
	GetBody() *AddressVerifyProResponseBody
}

type AddressVerifyProResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AddressVerifyProResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AddressVerifyProResponse) String() string {
	return dara.Prettify(s)
}

func (s AddressVerifyProResponse) GoString() string {
	return s.String()
}

func (s *AddressVerifyProResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AddressVerifyProResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AddressVerifyProResponse) GetBody() *AddressVerifyProResponseBody {
	return s.Body
}

func (s *AddressVerifyProResponse) SetHeaders(v map[string]*string) *AddressVerifyProResponse {
	s.Headers = v
	return s
}

func (s *AddressVerifyProResponse) SetStatusCode(v int32) *AddressVerifyProResponse {
	s.StatusCode = &v
	return s
}

func (s *AddressVerifyProResponse) SetBody(v *AddressVerifyProResponseBody) *AddressVerifyProResponse {
	s.Body = v
	return s
}

func (s *AddressVerifyProResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
