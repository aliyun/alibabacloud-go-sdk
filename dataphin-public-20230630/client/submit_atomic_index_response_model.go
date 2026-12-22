// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitAtomicIndexResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitAtomicIndexResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitAtomicIndexResponse
	GetStatusCode() *int32
	SetBody(v *SubmitAtomicIndexResponseBody) *SubmitAtomicIndexResponse
	GetBody() *SubmitAtomicIndexResponseBody
}

type SubmitAtomicIndexResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitAtomicIndexResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitAtomicIndexResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitAtomicIndexResponse) GoString() string {
	return s.String()
}

func (s *SubmitAtomicIndexResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitAtomicIndexResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitAtomicIndexResponse) GetBody() *SubmitAtomicIndexResponseBody {
	return s.Body
}

func (s *SubmitAtomicIndexResponse) SetHeaders(v map[string]*string) *SubmitAtomicIndexResponse {
	s.Headers = v
	return s
}

func (s *SubmitAtomicIndexResponse) SetStatusCode(v int32) *SubmitAtomicIndexResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitAtomicIndexResponse) SetBody(v *SubmitAtomicIndexResponseBody) *SubmitAtomicIndexResponse {
	s.Body = v
	return s
}

func (s *SubmitAtomicIndexResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
