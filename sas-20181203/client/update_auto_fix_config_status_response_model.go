// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAutoFixConfigStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateAutoFixConfigStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateAutoFixConfigStatusResponse
	GetStatusCode() *int32
	SetBody(v *UpdateAutoFixConfigStatusResponseBody) *UpdateAutoFixConfigStatusResponse
	GetBody() *UpdateAutoFixConfigStatusResponseBody
}

type UpdateAutoFixConfigStatusResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateAutoFixConfigStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateAutoFixConfigStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateAutoFixConfigStatusResponse) GoString() string {
	return s.String()
}

func (s *UpdateAutoFixConfigStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateAutoFixConfigStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateAutoFixConfigStatusResponse) GetBody() *UpdateAutoFixConfigStatusResponseBody {
	return s.Body
}

func (s *UpdateAutoFixConfigStatusResponse) SetHeaders(v map[string]*string) *UpdateAutoFixConfigStatusResponse {
	s.Headers = v
	return s
}

func (s *UpdateAutoFixConfigStatusResponse) SetStatusCode(v int32) *UpdateAutoFixConfigStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateAutoFixConfigStatusResponse) SetBody(v *UpdateAutoFixConfigStatusResponseBody) *UpdateAutoFixConfigStatusResponse {
	s.Body = v
	return s
}

func (s *UpdateAutoFixConfigStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
