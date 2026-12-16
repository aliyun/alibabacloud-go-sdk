// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateUserClawResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateUserClawResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateUserClawResponse
	GetStatusCode() *int32
	SetBody(v *UpdateUserClawResponseBody) *UpdateUserClawResponse
	GetBody() *UpdateUserClawResponseBody
}

type UpdateUserClawResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateUserClawResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateUserClawResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateUserClawResponse) GoString() string {
	return s.String()
}

func (s *UpdateUserClawResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateUserClawResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateUserClawResponse) GetBody() *UpdateUserClawResponseBody {
	return s.Body
}

func (s *UpdateUserClawResponse) SetHeaders(v map[string]*string) *UpdateUserClawResponse {
	s.Headers = v
	return s
}

func (s *UpdateUserClawResponse) SetStatusCode(v int32) *UpdateUserClawResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateUserClawResponse) SetBody(v *UpdateUserClawResponseBody) *UpdateUserClawResponse {
	s.Body = v
	return s
}

func (s *UpdateUserClawResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
