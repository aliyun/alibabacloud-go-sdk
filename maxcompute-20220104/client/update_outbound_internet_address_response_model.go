// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateOutboundInternetAddressResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateOutboundInternetAddressResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateOutboundInternetAddressResponse
	GetStatusCode() *int32
	SetBody(v *UpdateOutboundInternetAddressResponseBody) *UpdateOutboundInternetAddressResponse
	GetBody() *UpdateOutboundInternetAddressResponseBody
}

type UpdateOutboundInternetAddressResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateOutboundInternetAddressResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateOutboundInternetAddressResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateOutboundInternetAddressResponse) GoString() string {
	return s.String()
}

func (s *UpdateOutboundInternetAddressResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateOutboundInternetAddressResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateOutboundInternetAddressResponse) GetBody() *UpdateOutboundInternetAddressResponseBody {
	return s.Body
}

func (s *UpdateOutboundInternetAddressResponse) SetHeaders(v map[string]*string) *UpdateOutboundInternetAddressResponse {
	s.Headers = v
	return s
}

func (s *UpdateOutboundInternetAddressResponse) SetStatusCode(v int32) *UpdateOutboundInternetAddressResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateOutboundInternetAddressResponse) SetBody(v *UpdateOutboundInternetAddressResponseBody) *UpdateOutboundInternetAddressResponse {
	s.Body = v
	return s
}

func (s *UpdateOutboundInternetAddressResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
