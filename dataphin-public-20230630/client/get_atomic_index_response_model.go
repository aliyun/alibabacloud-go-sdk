// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAtomicIndexResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAtomicIndexResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAtomicIndexResponse
	GetStatusCode() *int32
	SetBody(v *GetAtomicIndexResponseBody) *GetAtomicIndexResponse
	GetBody() *GetAtomicIndexResponseBody
}

type GetAtomicIndexResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAtomicIndexResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAtomicIndexResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAtomicIndexResponse) GoString() string {
	return s.String()
}

func (s *GetAtomicIndexResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAtomicIndexResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAtomicIndexResponse) GetBody() *GetAtomicIndexResponseBody {
	return s.Body
}

func (s *GetAtomicIndexResponse) SetHeaders(v map[string]*string) *GetAtomicIndexResponse {
	s.Headers = v
	return s
}

func (s *GetAtomicIndexResponse) SetStatusCode(v int32) *GetAtomicIndexResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAtomicIndexResponse) SetBody(v *GetAtomicIndexResponseBody) *GetAtomicIndexResponse {
	s.Body = v
	return s
}

func (s *GetAtomicIndexResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
