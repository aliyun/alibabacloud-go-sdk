// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPageQueryProjectUserInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *PageQueryProjectUserInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *PageQueryProjectUserInfoResponse
	GetStatusCode() *int32
	SetBody(v *PageQueryProjectUserInfoResponseBody) *PageQueryProjectUserInfoResponse
	GetBody() *PageQueryProjectUserInfoResponseBody
}

type PageQueryProjectUserInfoResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *PageQueryProjectUserInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s PageQueryProjectUserInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s PageQueryProjectUserInfoResponse) GoString() string {
	return s.String()
}

func (s *PageQueryProjectUserInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *PageQueryProjectUserInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *PageQueryProjectUserInfoResponse) GetBody() *PageQueryProjectUserInfoResponseBody {
	return s.Body
}

func (s *PageQueryProjectUserInfoResponse) SetHeaders(v map[string]*string) *PageQueryProjectUserInfoResponse {
	s.Headers = v
	return s
}

func (s *PageQueryProjectUserInfoResponse) SetStatusCode(v int32) *PageQueryProjectUserInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *PageQueryProjectUserInfoResponse) SetBody(v *PageQueryProjectUserInfoResponseBody) *PageQueryProjectUserInfoResponse {
	s.Body = v
	return s
}

func (s *PageQueryProjectUserInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
