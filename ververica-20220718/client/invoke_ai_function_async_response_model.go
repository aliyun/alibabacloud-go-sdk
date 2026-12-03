// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInvokeAiFunctionAsyncResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *InvokeAiFunctionAsyncResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *InvokeAiFunctionAsyncResponse
	GetStatusCode() *int32
	SetBody(v *InvokeAiFunctionAsyncResponseBody) *InvokeAiFunctionAsyncResponse
	GetBody() *InvokeAiFunctionAsyncResponseBody
}

type InvokeAiFunctionAsyncResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *InvokeAiFunctionAsyncResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s InvokeAiFunctionAsyncResponse) String() string {
	return dara.Prettify(s)
}

func (s InvokeAiFunctionAsyncResponse) GoString() string {
	return s.String()
}

func (s *InvokeAiFunctionAsyncResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *InvokeAiFunctionAsyncResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *InvokeAiFunctionAsyncResponse) GetBody() *InvokeAiFunctionAsyncResponseBody {
	return s.Body
}

func (s *InvokeAiFunctionAsyncResponse) SetHeaders(v map[string]*string) *InvokeAiFunctionAsyncResponse {
	s.Headers = v
	return s
}

func (s *InvokeAiFunctionAsyncResponse) SetStatusCode(v int32) *InvokeAiFunctionAsyncResponse {
	s.StatusCode = &v
	return s
}

func (s *InvokeAiFunctionAsyncResponse) SetBody(v *InvokeAiFunctionAsyncResponseBody) *InvokeAiFunctionAsyncResponse {
	s.Body = v
	return s
}

func (s *InvokeAiFunctionAsyncResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
