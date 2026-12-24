// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateGlobalConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateGlobalConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateGlobalConfigResponse
	GetStatusCode() *int32
	SetBody(v *UpdateGlobalConfigResponseBody) *UpdateGlobalConfigResponse
	GetBody() *UpdateGlobalConfigResponseBody
}

type UpdateGlobalConfigResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateGlobalConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateGlobalConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateGlobalConfigResponse) GoString() string {
	return s.String()
}

func (s *UpdateGlobalConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateGlobalConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateGlobalConfigResponse) GetBody() *UpdateGlobalConfigResponseBody {
	return s.Body
}

func (s *UpdateGlobalConfigResponse) SetHeaders(v map[string]*string) *UpdateGlobalConfigResponse {
	s.Headers = v
	return s
}

func (s *UpdateGlobalConfigResponse) SetStatusCode(v int32) *UpdateGlobalConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateGlobalConfigResponse) SetBody(v *UpdateGlobalConfigResponseBody) *UpdateGlobalConfigResponse {
	s.Body = v
	return s
}

func (s *UpdateGlobalConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
