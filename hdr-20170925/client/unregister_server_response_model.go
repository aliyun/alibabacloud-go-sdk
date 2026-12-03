// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUnregisterServerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UnregisterServerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UnregisterServerResponse
	GetStatusCode() *int32
	SetBody(v *UnregisterServerResponseBody) *UnregisterServerResponse
	GetBody() *UnregisterServerResponseBody
}

type UnregisterServerResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UnregisterServerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UnregisterServerResponse) String() string {
	return dara.Prettify(s)
}

func (s UnregisterServerResponse) GoString() string {
	return s.String()
}

func (s *UnregisterServerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UnregisterServerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UnregisterServerResponse) GetBody() *UnregisterServerResponseBody {
	return s.Body
}

func (s *UnregisterServerResponse) SetHeaders(v map[string]*string) *UnregisterServerResponse {
	s.Headers = v
	return s
}

func (s *UnregisterServerResponse) SetStatusCode(v int32) *UnregisterServerResponse {
	s.StatusCode = &v
	return s
}

func (s *UnregisterServerResponse) SetBody(v *UnregisterServerResponseBody) *UnregisterServerResponse {
	s.Body = v
	return s
}

func (s *UnregisterServerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
