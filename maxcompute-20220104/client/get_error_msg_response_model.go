// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetErrorMsgResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetErrorMsgResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetErrorMsgResponse
	GetStatusCode() *int32
	SetBody(v *GetErrorMsgResponseBody) *GetErrorMsgResponse
	GetBody() *GetErrorMsgResponseBody
}

type GetErrorMsgResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetErrorMsgResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetErrorMsgResponse) String() string {
	return dara.Prettify(s)
}

func (s GetErrorMsgResponse) GoString() string {
	return s.String()
}

func (s *GetErrorMsgResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetErrorMsgResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetErrorMsgResponse) GetBody() *GetErrorMsgResponseBody {
	return s.Body
}

func (s *GetErrorMsgResponse) SetHeaders(v map[string]*string) *GetErrorMsgResponse {
	s.Headers = v
	return s
}

func (s *GetErrorMsgResponse) SetStatusCode(v int32) *GetErrorMsgResponse {
	s.StatusCode = &v
	return s
}

func (s *GetErrorMsgResponse) SetBody(v *GetErrorMsgResponseBody) *GetErrorMsgResponse {
	s.Body = v
	return s
}

func (s *GetErrorMsgResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
