// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMultiModalAsyncCancelResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *MultiModalAsyncCancelResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *MultiModalAsyncCancelResponse
	GetStatusCode() *int32
	SetBody(v *MultiModalAsyncCancelResponseBody) *MultiModalAsyncCancelResponse
	GetBody() *MultiModalAsyncCancelResponseBody
}

type MultiModalAsyncCancelResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *MultiModalAsyncCancelResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s MultiModalAsyncCancelResponse) String() string {
	return dara.Prettify(s)
}

func (s MultiModalAsyncCancelResponse) GoString() string {
	return s.String()
}

func (s *MultiModalAsyncCancelResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *MultiModalAsyncCancelResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *MultiModalAsyncCancelResponse) GetBody() *MultiModalAsyncCancelResponseBody {
	return s.Body
}

func (s *MultiModalAsyncCancelResponse) SetHeaders(v map[string]*string) *MultiModalAsyncCancelResponse {
	s.Headers = v
	return s
}

func (s *MultiModalAsyncCancelResponse) SetStatusCode(v int32) *MultiModalAsyncCancelResponse {
	s.StatusCode = &v
	return s
}

func (s *MultiModalAsyncCancelResponse) SetBody(v *MultiModalAsyncCancelResponseBody) *MultiModalAsyncCancelResponse {
	s.Body = v
	return s
}

func (s *MultiModalAsyncCancelResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
