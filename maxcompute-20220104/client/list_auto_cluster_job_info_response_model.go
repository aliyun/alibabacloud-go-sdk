// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoClusterJobInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAutoClusterJobInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAutoClusterJobInfoResponse
	GetStatusCode() *int32
	SetBody(v *ListAutoClusterJobInfoResponseBody) *ListAutoClusterJobInfoResponse
	GetBody() *ListAutoClusterJobInfoResponseBody
}

type ListAutoClusterJobInfoResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAutoClusterJobInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAutoClusterJobInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterJobInfoResponse) GoString() string {
	return s.String()
}

func (s *ListAutoClusterJobInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAutoClusterJobInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAutoClusterJobInfoResponse) GetBody() *ListAutoClusterJobInfoResponseBody {
	return s.Body
}

func (s *ListAutoClusterJobInfoResponse) SetHeaders(v map[string]*string) *ListAutoClusterJobInfoResponse {
	s.Headers = v
	return s
}

func (s *ListAutoClusterJobInfoResponse) SetStatusCode(v int32) *ListAutoClusterJobInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAutoClusterJobInfoResponse) SetBody(v *ListAutoClusterJobInfoResponseBody) *ListAutoClusterJobInfoResponse {
	s.Body = v
	return s
}

func (s *ListAutoClusterJobInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
