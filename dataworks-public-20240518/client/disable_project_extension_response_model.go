// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableProjectExtensionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DisableProjectExtensionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DisableProjectExtensionResponse
	GetStatusCode() *int32
	SetBody(v *DisableProjectExtensionResponseBody) *DisableProjectExtensionResponse
	GetBody() *DisableProjectExtensionResponseBody
}

type DisableProjectExtensionResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DisableProjectExtensionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DisableProjectExtensionResponse) String() string {
	return dara.Prettify(s)
}

func (s DisableProjectExtensionResponse) GoString() string {
	return s.String()
}

func (s *DisableProjectExtensionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DisableProjectExtensionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DisableProjectExtensionResponse) GetBody() *DisableProjectExtensionResponseBody {
	return s.Body
}

func (s *DisableProjectExtensionResponse) SetHeaders(v map[string]*string) *DisableProjectExtensionResponse {
	s.Headers = v
	return s
}

func (s *DisableProjectExtensionResponse) SetStatusCode(v int32) *DisableProjectExtensionResponse {
	s.StatusCode = &v
	return s
}

func (s *DisableProjectExtensionResponse) SetBody(v *DisableProjectExtensionResponseBody) *DisableProjectExtensionResponse {
	s.Body = v
	return s
}

func (s *DisableProjectExtensionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
