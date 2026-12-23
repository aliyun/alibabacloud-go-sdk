// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryUserMinutesPermissionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *QueryUserMinutesPermissionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *QueryUserMinutesPermissionResponse
	GetStatusCode() *int32
	SetBody(v *QueryUserMinutesPermissionResponseBody) *QueryUserMinutesPermissionResponse
	GetBody() *QueryUserMinutesPermissionResponseBody
}

type QueryUserMinutesPermissionResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryUserMinutesPermissionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryUserMinutesPermissionResponse) String() string {
	return dara.Prettify(s)
}

func (s QueryUserMinutesPermissionResponse) GoString() string {
	return s.String()
}

func (s *QueryUserMinutesPermissionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *QueryUserMinutesPermissionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *QueryUserMinutesPermissionResponse) GetBody() *QueryUserMinutesPermissionResponseBody {
	return s.Body
}

func (s *QueryUserMinutesPermissionResponse) SetHeaders(v map[string]*string) *QueryUserMinutesPermissionResponse {
	s.Headers = v
	return s
}

func (s *QueryUserMinutesPermissionResponse) SetStatusCode(v int32) *QueryUserMinutesPermissionResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryUserMinutesPermissionResponse) SetBody(v *QueryUserMinutesPermissionResponseBody) *QueryUserMinutesPermissionResponse {
	s.Body = v
	return s
}

func (s *QueryUserMinutesPermissionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
