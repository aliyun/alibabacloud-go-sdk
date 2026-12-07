// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMessageInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *MessageInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *MessageInfoResponse
	GetStatusCode() *int32
	SetBody(v *MessageInfoResponseBody) *MessageInfoResponse
	GetBody() *MessageInfoResponseBody
}

type MessageInfoResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *MessageInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s MessageInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s MessageInfoResponse) GoString() string {
	return s.String()
}

func (s *MessageInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *MessageInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *MessageInfoResponse) GetBody() *MessageInfoResponseBody {
	return s.Body
}

func (s *MessageInfoResponse) SetHeaders(v map[string]*string) *MessageInfoResponse {
	s.Headers = v
	return s
}

func (s *MessageInfoResponse) SetStatusCode(v int32) *MessageInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *MessageInfoResponse) SetBody(v *MessageInfoResponseBody) *MessageInfoResponse {
	s.Body = v
	return s
}

func (s *MessageInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
