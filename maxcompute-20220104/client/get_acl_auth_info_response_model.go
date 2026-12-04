// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAclAuthInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAclAuthInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAclAuthInfoResponse
	GetStatusCode() *int32
	SetBody(v *GetAclAuthInfoResponseBody) *GetAclAuthInfoResponse
	GetBody() *GetAclAuthInfoResponseBody
}

type GetAclAuthInfoResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAclAuthInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAclAuthInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAclAuthInfoResponse) GoString() string {
	return s.String()
}

func (s *GetAclAuthInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAclAuthInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAclAuthInfoResponse) GetBody() *GetAclAuthInfoResponseBody {
	return s.Body
}

func (s *GetAclAuthInfoResponse) SetHeaders(v map[string]*string) *GetAclAuthInfoResponse {
	s.Headers = v
	return s
}

func (s *GetAclAuthInfoResponse) SetStatusCode(v int32) *GetAclAuthInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAclAuthInfoResponse) SetBody(v *GetAclAuthInfoResponseBody) *GetAclAuthInfoResponse {
	s.Body = v
	return s
}

func (s *GetAclAuthInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
