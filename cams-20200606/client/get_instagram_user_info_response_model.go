// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetInstagramUserInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetInstagramUserInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetInstagramUserInfoResponse
	GetStatusCode() *int32
	SetBody(v *GetInstagramUserInfoResponseBody) *GetInstagramUserInfoResponse
	GetBody() *GetInstagramUserInfoResponseBody
}

type GetInstagramUserInfoResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetInstagramUserInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetInstagramUserInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s GetInstagramUserInfoResponse) GoString() string {
	return s.String()
}

func (s *GetInstagramUserInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetInstagramUserInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetInstagramUserInfoResponse) GetBody() *GetInstagramUserInfoResponseBody {
	return s.Body
}

func (s *GetInstagramUserInfoResponse) SetHeaders(v map[string]*string) *GetInstagramUserInfoResponse {
	s.Headers = v
	return s
}

func (s *GetInstagramUserInfoResponse) SetStatusCode(v int32) *GetInstagramUserInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *GetInstagramUserInfoResponse) SetBody(v *GetInstagramUserInfoResponseBody) *GetInstagramUserInfoResponse {
	s.Body = v
	return s
}

func (s *GetInstagramUserInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
