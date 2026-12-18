// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAppTranslateConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateAppTranslateConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateAppTranslateConfigResponse
	GetStatusCode() *int32
	SetBody(v *UpdateAppTranslateConfigResponseBody) *UpdateAppTranslateConfigResponse
	GetBody() *UpdateAppTranslateConfigResponseBody
}

type UpdateAppTranslateConfigResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateAppTranslateConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateAppTranslateConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateAppTranslateConfigResponse) GoString() string {
	return s.String()
}

func (s *UpdateAppTranslateConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateAppTranslateConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateAppTranslateConfigResponse) GetBody() *UpdateAppTranslateConfigResponseBody {
	return s.Body
}

func (s *UpdateAppTranslateConfigResponse) SetHeaders(v map[string]*string) *UpdateAppTranslateConfigResponse {
	s.Headers = v
	return s
}

func (s *UpdateAppTranslateConfigResponse) SetStatusCode(v int32) *UpdateAppTranslateConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateAppTranslateConfigResponse) SetBody(v *UpdateAppTranslateConfigResponseBody) *UpdateAppTranslateConfigResponse {
	s.Body = v
	return s
}

func (s *UpdateAppTranslateConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
