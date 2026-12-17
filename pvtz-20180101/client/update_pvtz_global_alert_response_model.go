// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePvtzGlobalAlertResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdatePvtzGlobalAlertResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdatePvtzGlobalAlertResponse
	GetStatusCode() *int32
	SetBody(v *UpdatePvtzGlobalAlertResponseBody) *UpdatePvtzGlobalAlertResponse
	GetBody() *UpdatePvtzGlobalAlertResponseBody
}

type UpdatePvtzGlobalAlertResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdatePvtzGlobalAlertResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdatePvtzGlobalAlertResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdatePvtzGlobalAlertResponse) GoString() string {
	return s.String()
}

func (s *UpdatePvtzGlobalAlertResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdatePvtzGlobalAlertResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdatePvtzGlobalAlertResponse) GetBody() *UpdatePvtzGlobalAlertResponseBody {
	return s.Body
}

func (s *UpdatePvtzGlobalAlertResponse) SetHeaders(v map[string]*string) *UpdatePvtzGlobalAlertResponse {
	s.Headers = v
	return s
}

func (s *UpdatePvtzGlobalAlertResponse) SetStatusCode(v int32) *UpdatePvtzGlobalAlertResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdatePvtzGlobalAlertResponse) SetBody(v *UpdatePvtzGlobalAlertResponseBody) *UpdatePvtzGlobalAlertResponse {
	s.Body = v
	return s
}

func (s *UpdatePvtzGlobalAlertResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
