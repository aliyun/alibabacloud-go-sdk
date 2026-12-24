// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAtomicIndexVersionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAtomicIndexVersionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAtomicIndexVersionResponse
	GetStatusCode() *int32
	SetBody(v *GetAtomicIndexVersionResponseBody) *GetAtomicIndexVersionResponse
	GetBody() *GetAtomicIndexVersionResponseBody
}

type GetAtomicIndexVersionResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAtomicIndexVersionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAtomicIndexVersionResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAtomicIndexVersionResponse) GoString() string {
	return s.String()
}

func (s *GetAtomicIndexVersionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAtomicIndexVersionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAtomicIndexVersionResponse) GetBody() *GetAtomicIndexVersionResponseBody {
	return s.Body
}

func (s *GetAtomicIndexVersionResponse) SetHeaders(v map[string]*string) *GetAtomicIndexVersionResponse {
	s.Headers = v
	return s
}

func (s *GetAtomicIndexVersionResponse) SetStatusCode(v int32) *GetAtomicIndexVersionResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAtomicIndexVersionResponse) SetBody(v *GetAtomicIndexVersionResponseBody) *GetAtomicIndexVersionResponse {
	s.Body = v
	return s
}

func (s *GetAtomicIndexVersionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
