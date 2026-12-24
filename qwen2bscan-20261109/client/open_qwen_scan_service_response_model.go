// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOpenQwenScanServiceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *OpenQwenScanServiceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *OpenQwenScanServiceResponse
	GetStatusCode() *int32
	SetBody(v *OpenQwenScanServiceResponseBody) *OpenQwenScanServiceResponse
	GetBody() *OpenQwenScanServiceResponseBody
}

type OpenQwenScanServiceResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *OpenQwenScanServiceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s OpenQwenScanServiceResponse) String() string {
	return dara.Prettify(s)
}

func (s OpenQwenScanServiceResponse) GoString() string {
	return s.String()
}

func (s *OpenQwenScanServiceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *OpenQwenScanServiceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *OpenQwenScanServiceResponse) GetBody() *OpenQwenScanServiceResponseBody {
	return s.Body
}

func (s *OpenQwenScanServiceResponse) SetHeaders(v map[string]*string) *OpenQwenScanServiceResponse {
	s.Headers = v
	return s
}

func (s *OpenQwenScanServiceResponse) SetStatusCode(v int32) *OpenQwenScanServiceResponse {
	s.StatusCode = &v
	return s
}

func (s *OpenQwenScanServiceResponse) SetBody(v *OpenQwenScanServiceResponseBody) *OpenQwenScanServiceResponse {
	s.Body = v
	return s
}

func (s *OpenQwenScanServiceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
