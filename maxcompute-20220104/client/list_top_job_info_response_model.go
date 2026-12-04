// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTopJobInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListTopJobInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListTopJobInfoResponse
	GetStatusCode() *int32
	SetBody(v *ListTopJobInfoResponseBody) *ListTopJobInfoResponse
	GetBody() *ListTopJobInfoResponseBody
}

type ListTopJobInfoResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListTopJobInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListTopJobInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s ListTopJobInfoResponse) GoString() string {
	return s.String()
}

func (s *ListTopJobInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListTopJobInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListTopJobInfoResponse) GetBody() *ListTopJobInfoResponseBody {
	return s.Body
}

func (s *ListTopJobInfoResponse) SetHeaders(v map[string]*string) *ListTopJobInfoResponse {
	s.Headers = v
	return s
}

func (s *ListTopJobInfoResponse) SetStatusCode(v int32) *ListTopJobInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *ListTopJobInfoResponse) SetBody(v *ListTopJobInfoResponseBody) *ListTopJobInfoResponse {
	s.Body = v
	return s
}

func (s *ListTopJobInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
