// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListOutboundInternetAddressResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListOutboundInternetAddressResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListOutboundInternetAddressResponse
	GetStatusCode() *int32
	SetBody(v *ListOutboundInternetAddressResponseBody) *ListOutboundInternetAddressResponse
	GetBody() *ListOutboundInternetAddressResponseBody
}

type ListOutboundInternetAddressResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListOutboundInternetAddressResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListOutboundInternetAddressResponse) String() string {
	return dara.Prettify(s)
}

func (s ListOutboundInternetAddressResponse) GoString() string {
	return s.String()
}

func (s *ListOutboundInternetAddressResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListOutboundInternetAddressResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListOutboundInternetAddressResponse) GetBody() *ListOutboundInternetAddressResponseBody {
	return s.Body
}

func (s *ListOutboundInternetAddressResponse) SetHeaders(v map[string]*string) *ListOutboundInternetAddressResponse {
	s.Headers = v
	return s
}

func (s *ListOutboundInternetAddressResponse) SetStatusCode(v int32) *ListOutboundInternetAddressResponse {
	s.StatusCode = &v
	return s
}

func (s *ListOutboundInternetAddressResponse) SetBody(v *ListOutboundInternetAddressResponseBody) *ListOutboundInternetAddressResponse {
	s.Body = v
	return s
}

func (s *ListOutboundInternetAddressResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
