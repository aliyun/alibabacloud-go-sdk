// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReversedRegisterServerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ReversedRegisterServerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ReversedRegisterServerResponse
	GetStatusCode() *int32
	SetBody(v *ReversedRegisterServerResponseBody) *ReversedRegisterServerResponse
	GetBody() *ReversedRegisterServerResponseBody
}

type ReversedRegisterServerResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ReversedRegisterServerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ReversedRegisterServerResponse) String() string {
	return dara.Prettify(s)
}

func (s ReversedRegisterServerResponse) GoString() string {
	return s.String()
}

func (s *ReversedRegisterServerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ReversedRegisterServerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ReversedRegisterServerResponse) GetBody() *ReversedRegisterServerResponseBody {
	return s.Body
}

func (s *ReversedRegisterServerResponse) SetHeaders(v map[string]*string) *ReversedRegisterServerResponse {
	s.Headers = v
	return s
}

func (s *ReversedRegisterServerResponse) SetStatusCode(v int32) *ReversedRegisterServerResponse {
	s.StatusCode = &v
	return s
}

func (s *ReversedRegisterServerResponse) SetBody(v *ReversedRegisterServerResponseBody) *ReversedRegisterServerResponse {
	s.Body = v
	return s
}

func (s *ReversedRegisterServerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
