// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDimTableResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateDimTableResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateDimTableResponse
	GetStatusCode() *int32
	SetBody(v *UpdateDimTableResponseBody) *UpdateDimTableResponse
	GetBody() *UpdateDimTableResponseBody
}

type UpdateDimTableResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateDimTableResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateDimTableResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateDimTableResponse) GoString() string {
	return s.String()
}

func (s *UpdateDimTableResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateDimTableResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateDimTableResponse) GetBody() *UpdateDimTableResponseBody {
	return s.Body
}

func (s *UpdateDimTableResponse) SetHeaders(v map[string]*string) *UpdateDimTableResponse {
	s.Headers = v
	return s
}

func (s *UpdateDimTableResponse) SetStatusCode(v int32) *UpdateDimTableResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateDimTableResponse) SetBody(v *UpdateDimTableResponseBody) *UpdateDimTableResponse {
	s.Body = v
	return s
}

func (s *UpdateDimTableResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
