// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPluginSupportKernelStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListPluginSupportKernelStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListPluginSupportKernelStatusResponse
	GetStatusCode() *int32
	SetBody(v *ListPluginSupportKernelStatusResponseBody) *ListPluginSupportKernelStatusResponse
	GetBody() *ListPluginSupportKernelStatusResponseBody
}

type ListPluginSupportKernelStatusResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListPluginSupportKernelStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListPluginSupportKernelStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s ListPluginSupportKernelStatusResponse) GoString() string {
	return s.String()
}

func (s *ListPluginSupportKernelStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListPluginSupportKernelStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListPluginSupportKernelStatusResponse) GetBody() *ListPluginSupportKernelStatusResponseBody {
	return s.Body
}

func (s *ListPluginSupportKernelStatusResponse) SetHeaders(v map[string]*string) *ListPluginSupportKernelStatusResponse {
	s.Headers = v
	return s
}

func (s *ListPluginSupportKernelStatusResponse) SetStatusCode(v int32) *ListPluginSupportKernelStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *ListPluginSupportKernelStatusResponse) SetBody(v *ListPluginSupportKernelStatusResponseBody) *ListPluginSupportKernelStatusResponse {
	s.Body = v
	return s
}

func (s *ListPluginSupportKernelStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
