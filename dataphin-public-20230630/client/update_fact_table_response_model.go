// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateFactTableResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateFactTableResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateFactTableResponse
	GetStatusCode() *int32
	SetBody(v *UpdateFactTableResponseBody) *UpdateFactTableResponse
	GetBody() *UpdateFactTableResponseBody
}

type UpdateFactTableResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateFactTableResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateFactTableResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateFactTableResponse) GoString() string {
	return s.String()
}

func (s *UpdateFactTableResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateFactTableResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateFactTableResponse) GetBody() *UpdateFactTableResponseBody {
	return s.Body
}

func (s *UpdateFactTableResponse) SetHeaders(v map[string]*string) *UpdateFactTableResponse {
	s.Headers = v
	return s
}

func (s *UpdateFactTableResponse) SetStatusCode(v int32) *UpdateFactTableResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateFactTableResponse) SetBody(v *UpdateFactTableResponseBody) *UpdateFactTableResponse {
	s.Body = v
	return s
}

func (s *UpdateFactTableResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
