// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAtomicIndexResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAtomicIndexResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAtomicIndexResponse
	GetStatusCode() *int32
	SetBody(v *ListAtomicIndexResponseBody) *ListAtomicIndexResponse
	GetBody() *ListAtomicIndexResponseBody
}

type ListAtomicIndexResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAtomicIndexResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAtomicIndexResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAtomicIndexResponse) GoString() string {
	return s.String()
}

func (s *ListAtomicIndexResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAtomicIndexResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAtomicIndexResponse) GetBody() *ListAtomicIndexResponseBody {
	return s.Body
}

func (s *ListAtomicIndexResponse) SetHeaders(v map[string]*string) *ListAtomicIndexResponse {
	s.Headers = v
	return s
}

func (s *ListAtomicIndexResponse) SetStatusCode(v int32) *ListAtomicIndexResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAtomicIndexResponse) SetBody(v *ListAtomicIndexResponseBody) *ListAtomicIndexResponse {
	s.Body = v
	return s
}

func (s *ListAtomicIndexResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
