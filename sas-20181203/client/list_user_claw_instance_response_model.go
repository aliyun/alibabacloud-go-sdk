// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUserClawInstanceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListUserClawInstanceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListUserClawInstanceResponse
	GetStatusCode() *int32
	SetBody(v *ListUserClawInstanceResponseBody) *ListUserClawInstanceResponse
	GetBody() *ListUserClawInstanceResponseBody
}

type ListUserClawInstanceResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListUserClawInstanceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListUserClawInstanceResponse) String() string {
	return dara.Prettify(s)
}

func (s ListUserClawInstanceResponse) GoString() string {
	return s.String()
}

func (s *ListUserClawInstanceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListUserClawInstanceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListUserClawInstanceResponse) GetBody() *ListUserClawInstanceResponseBody {
	return s.Body
}

func (s *ListUserClawInstanceResponse) SetHeaders(v map[string]*string) *ListUserClawInstanceResponse {
	s.Headers = v
	return s
}

func (s *ListUserClawInstanceResponse) SetStatusCode(v int32) *ListUserClawInstanceResponse {
	s.StatusCode = &v
	return s
}

func (s *ListUserClawInstanceResponse) SetBody(v *ListUserClawInstanceResponseBody) *ListUserClawInstanceResponse {
	s.Body = v
	return s
}

func (s *ListUserClawInstanceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
