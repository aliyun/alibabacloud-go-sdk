// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInvokeGymActionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *InvokeGymActionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *InvokeGymActionResponse
	GetStatusCode() *int32
	SetBody(v *InvokeGymActionResponseBody) *InvokeGymActionResponse
	GetBody() *InvokeGymActionResponseBody
}

type InvokeGymActionResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *InvokeGymActionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s InvokeGymActionResponse) String() string {
	return dara.Prettify(s)
}

func (s InvokeGymActionResponse) GoString() string {
	return s.String()
}

func (s *InvokeGymActionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *InvokeGymActionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *InvokeGymActionResponse) GetBody() *InvokeGymActionResponseBody {
	return s.Body
}

func (s *InvokeGymActionResponse) SetHeaders(v map[string]*string) *InvokeGymActionResponse {
	s.Headers = v
	return s
}

func (s *InvokeGymActionResponse) SetStatusCode(v int32) *InvokeGymActionResponse {
	s.StatusCode = &v
	return s
}

func (s *InvokeGymActionResponse) SetBody(v *InvokeGymActionResponseBody) *InvokeGymActionResponse {
	s.Body = v
	return s
}

func (s *InvokeGymActionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
