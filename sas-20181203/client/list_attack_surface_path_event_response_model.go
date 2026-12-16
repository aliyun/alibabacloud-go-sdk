// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAttackSurfacePathEventResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAttackSurfacePathEventResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAttackSurfacePathEventResponse
	GetStatusCode() *int32
	SetBody(v *ListAttackSurfacePathEventResponseBody) *ListAttackSurfacePathEventResponse
	GetBody() *ListAttackSurfacePathEventResponseBody
}

type ListAttackSurfacePathEventResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAttackSurfacePathEventResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAttackSurfacePathEventResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAttackSurfacePathEventResponse) GoString() string {
	return s.String()
}

func (s *ListAttackSurfacePathEventResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAttackSurfacePathEventResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAttackSurfacePathEventResponse) GetBody() *ListAttackSurfacePathEventResponseBody {
	return s.Body
}

func (s *ListAttackSurfacePathEventResponse) SetHeaders(v map[string]*string) *ListAttackSurfacePathEventResponse {
	s.Headers = v
	return s
}

func (s *ListAttackSurfacePathEventResponse) SetStatusCode(v int32) *ListAttackSurfacePathEventResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAttackSurfacePathEventResponse) SetBody(v *ListAttackSurfacePathEventResponseBody) *ListAttackSurfacePathEventResponse {
	s.Body = v
	return s
}

func (s *ListAttackSurfacePathEventResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
