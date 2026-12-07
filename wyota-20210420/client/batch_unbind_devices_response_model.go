// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchUnbindDevicesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *BatchUnbindDevicesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *BatchUnbindDevicesResponse
	GetStatusCode() *int32
	SetBody(v *BatchUnbindDevicesResponseBody) *BatchUnbindDevicesResponse
	GetBody() *BatchUnbindDevicesResponseBody
}

type BatchUnbindDevicesResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *BatchUnbindDevicesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BatchUnbindDevicesResponse) String() string {
	return dara.Prettify(s)
}

func (s BatchUnbindDevicesResponse) GoString() string {
	return s.String()
}

func (s *BatchUnbindDevicesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *BatchUnbindDevicesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *BatchUnbindDevicesResponse) GetBody() *BatchUnbindDevicesResponseBody {
	return s.Body
}

func (s *BatchUnbindDevicesResponse) SetHeaders(v map[string]*string) *BatchUnbindDevicesResponse {
	s.Headers = v
	return s
}

func (s *BatchUnbindDevicesResponse) SetStatusCode(v int32) *BatchUnbindDevicesResponse {
	s.StatusCode = &v
	return s
}

func (s *BatchUnbindDevicesResponse) SetBody(v *BatchUnbindDevicesResponseBody) *BatchUnbindDevicesResponse {
	s.Body = v
	return s
}

func (s *BatchUnbindDevicesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
