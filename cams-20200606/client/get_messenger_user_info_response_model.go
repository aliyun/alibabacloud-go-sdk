// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMessengerUserInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetMessengerUserInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetMessengerUserInfoResponse
	GetStatusCode() *int32
	SetBody(v *GetMessengerUserInfoResponseBody) *GetMessengerUserInfoResponse
	GetBody() *GetMessengerUserInfoResponseBody
}

type GetMessengerUserInfoResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetMessengerUserInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetMessengerUserInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s GetMessengerUserInfoResponse) GoString() string {
	return s.String()
}

func (s *GetMessengerUserInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetMessengerUserInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetMessengerUserInfoResponse) GetBody() *GetMessengerUserInfoResponseBody {
	return s.Body
}

func (s *GetMessengerUserInfoResponse) SetHeaders(v map[string]*string) *GetMessengerUserInfoResponse {
	s.Headers = v
	return s
}

func (s *GetMessengerUserInfoResponse) SetStatusCode(v int32) *GetMessengerUserInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *GetMessengerUserInfoResponse) SetBody(v *GetMessengerUserInfoResponseBody) *GetMessengerUserInfoResponse {
	s.Body = v
	return s
}

func (s *GetMessengerUserInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
