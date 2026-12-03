// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInvokeDesktopServiceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *InvokeDesktopServiceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *InvokeDesktopServiceResponse
	GetStatusCode() *int32
}

type InvokeDesktopServiceResponse struct {
	Headers    map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
}

func (s InvokeDesktopServiceResponse) String() string {
	return dara.Prettify(s)
}

func (s InvokeDesktopServiceResponse) GoString() string {
	return s.String()
}

func (s *InvokeDesktopServiceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *InvokeDesktopServiceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *InvokeDesktopServiceResponse) SetHeaders(v map[string]*string) *InvokeDesktopServiceResponse {
	s.Headers = v
	return s
}

func (s *InvokeDesktopServiceResponse) SetStatusCode(v int32) *InvokeDesktopServiceResponse {
	s.StatusCode = &v
	return s
}

func (s *InvokeDesktopServiceResponse) Validate() error {
	return dara.Validate(s)
}
