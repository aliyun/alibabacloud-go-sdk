// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUnbindSdnDeviceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UnbindSdnDeviceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UnbindSdnDeviceResponse
	GetStatusCode() *int32
	SetBody(v *UnbindSdnDeviceResponseBody) *UnbindSdnDeviceResponse
	GetBody() *UnbindSdnDeviceResponseBody
}

type UnbindSdnDeviceResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UnbindSdnDeviceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UnbindSdnDeviceResponse) String() string {
	return dara.Prettify(s)
}

func (s UnbindSdnDeviceResponse) GoString() string {
	return s.String()
}

func (s *UnbindSdnDeviceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UnbindSdnDeviceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UnbindSdnDeviceResponse) GetBody() *UnbindSdnDeviceResponseBody {
	return s.Body
}

func (s *UnbindSdnDeviceResponse) SetHeaders(v map[string]*string) *UnbindSdnDeviceResponse {
	s.Headers = v
	return s
}

func (s *UnbindSdnDeviceResponse) SetStatusCode(v int32) *UnbindSdnDeviceResponse {
	s.StatusCode = &v
	return s
}

func (s *UnbindSdnDeviceResponse) SetBody(v *UnbindSdnDeviceResponseBody) *UnbindSdnDeviceResponse {
	s.Body = v
	return s
}

func (s *UnbindSdnDeviceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
