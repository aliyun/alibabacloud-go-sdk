// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateEnumDimTableResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateEnumDimTableResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateEnumDimTableResponse
	GetStatusCode() *int32
	SetBody(v *UpdateEnumDimTableResponseBody) *UpdateEnumDimTableResponse
	GetBody() *UpdateEnumDimTableResponseBody
}

type UpdateEnumDimTableResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateEnumDimTableResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateEnumDimTableResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateEnumDimTableResponse) GoString() string {
	return s.String()
}

func (s *UpdateEnumDimTableResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateEnumDimTableResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateEnumDimTableResponse) GetBody() *UpdateEnumDimTableResponseBody {
	return s.Body
}

func (s *UpdateEnumDimTableResponse) SetHeaders(v map[string]*string) *UpdateEnumDimTableResponse {
	s.Headers = v
	return s
}

func (s *UpdateEnumDimTableResponse) SetStatusCode(v int32) *UpdateEnumDimTableResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateEnumDimTableResponse) SetBody(v *UpdateEnumDimTableResponseBody) *UpdateEnumDimTableResponse {
	s.Body = v
	return s
}

func (s *UpdateEnumDimTableResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
