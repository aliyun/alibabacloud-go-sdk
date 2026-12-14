// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUserInvitationCodesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListUserInvitationCodesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListUserInvitationCodesResponse
	GetStatusCode() *int32
	SetBody(v *ListUserInvitationCodesResponseBody) *ListUserInvitationCodesResponse
	GetBody() *ListUserInvitationCodesResponseBody
}

type ListUserInvitationCodesResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListUserInvitationCodesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListUserInvitationCodesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListUserInvitationCodesResponse) GoString() string {
	return s.String()
}

func (s *ListUserInvitationCodesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListUserInvitationCodesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListUserInvitationCodesResponse) GetBody() *ListUserInvitationCodesResponseBody {
	return s.Body
}

func (s *ListUserInvitationCodesResponse) SetHeaders(v map[string]*string) *ListUserInvitationCodesResponse {
	s.Headers = v
	return s
}

func (s *ListUserInvitationCodesResponse) SetStatusCode(v int32) *ListUserInvitationCodesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListUserInvitationCodesResponse) SetBody(v *ListUserInvitationCodesResponseBody) *ListUserInvitationCodesResponse {
	s.Body = v
	return s
}

func (s *ListUserInvitationCodesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
