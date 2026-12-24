// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetHomoAtomicIndexResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetHomoAtomicIndexResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetHomoAtomicIndexResponse
	GetStatusCode() *int32
	SetBody(v *GetHomoAtomicIndexResponseBody) *GetHomoAtomicIndexResponse
	GetBody() *GetHomoAtomicIndexResponseBody
}

type GetHomoAtomicIndexResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetHomoAtomicIndexResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetHomoAtomicIndexResponse) String() string {
	return dara.Prettify(s)
}

func (s GetHomoAtomicIndexResponse) GoString() string {
	return s.String()
}

func (s *GetHomoAtomicIndexResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetHomoAtomicIndexResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetHomoAtomicIndexResponse) GetBody() *GetHomoAtomicIndexResponseBody {
	return s.Body
}

func (s *GetHomoAtomicIndexResponse) SetHeaders(v map[string]*string) *GetHomoAtomicIndexResponse {
	s.Headers = v
	return s
}

func (s *GetHomoAtomicIndexResponse) SetStatusCode(v int32) *GetHomoAtomicIndexResponse {
	s.StatusCode = &v
	return s
}

func (s *GetHomoAtomicIndexResponse) SetBody(v *GetHomoAtomicIndexResponseBody) *GetHomoAtomicIndexResponse {
	s.Body = v
	return s
}

func (s *GetHomoAtomicIndexResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
