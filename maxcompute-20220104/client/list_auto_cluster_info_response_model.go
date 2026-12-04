// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoClusterInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAutoClusterInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAutoClusterInfoResponse
	GetStatusCode() *int32
	SetBody(v *ListAutoClusterInfoResponseBody) *ListAutoClusterInfoResponse
	GetBody() *ListAutoClusterInfoResponseBody
}

type ListAutoClusterInfoResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAutoClusterInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAutoClusterInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterInfoResponse) GoString() string {
	return s.String()
}

func (s *ListAutoClusterInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAutoClusterInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAutoClusterInfoResponse) GetBody() *ListAutoClusterInfoResponseBody {
	return s.Body
}

func (s *ListAutoClusterInfoResponse) SetHeaders(v map[string]*string) *ListAutoClusterInfoResponse {
	s.Headers = v
	return s
}

func (s *ListAutoClusterInfoResponse) SetStatusCode(v int32) *ListAutoClusterInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAutoClusterInfoResponse) SetBody(v *ListAutoClusterInfoResponseBody) *ListAutoClusterInfoResponse {
	s.Body = v
	return s
}

func (s *ListAutoClusterInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
