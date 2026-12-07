// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIpGeolocationResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListIpGeolocationResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListIpGeolocationResponse
	GetStatusCode() *int32
	SetBody(v *ListIpGeolocationResponseBody) *ListIpGeolocationResponse
	GetBody() *ListIpGeolocationResponseBody
}

type ListIpGeolocationResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListIpGeolocationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListIpGeolocationResponse) String() string {
	return dara.Prettify(s)
}

func (s ListIpGeolocationResponse) GoString() string {
	return s.String()
}

func (s *ListIpGeolocationResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListIpGeolocationResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListIpGeolocationResponse) GetBody() *ListIpGeolocationResponseBody {
	return s.Body
}

func (s *ListIpGeolocationResponse) SetHeaders(v map[string]*string) *ListIpGeolocationResponse {
	s.Headers = v
	return s
}

func (s *ListIpGeolocationResponse) SetStatusCode(v int32) *ListIpGeolocationResponse {
	s.StatusCode = &v
	return s
}

func (s *ListIpGeolocationResponse) SetBody(v *ListIpGeolocationResponseBody) *ListIpGeolocationResponse {
	s.Body = v
	return s
}

func (s *ListIpGeolocationResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
