// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAtomicIndexResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteAtomicIndexResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteAtomicIndexResponse
	GetStatusCode() *int32
	SetBody(v *DeleteAtomicIndexResponseBody) *DeleteAtomicIndexResponse
	GetBody() *DeleteAtomicIndexResponseBody
}

type DeleteAtomicIndexResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteAtomicIndexResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteAtomicIndexResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteAtomicIndexResponse) GoString() string {
	return s.String()
}

func (s *DeleteAtomicIndexResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteAtomicIndexResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteAtomicIndexResponse) GetBody() *DeleteAtomicIndexResponseBody {
	return s.Body
}

func (s *DeleteAtomicIndexResponse) SetHeaders(v map[string]*string) *DeleteAtomicIndexResponse {
	s.Headers = v
	return s
}

func (s *DeleteAtomicIndexResponse) SetStatusCode(v int32) *DeleteAtomicIndexResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteAtomicIndexResponse) SetBody(v *DeleteAtomicIndexResponseBody) *DeleteAtomicIndexResponse {
	s.Body = v
	return s
}

func (s *DeleteAtomicIndexResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
