// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteInvitationCodeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteInvitationCodeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteInvitationCodeResponse
	GetStatusCode() *int32
	SetBody(v *DeleteInvitationCodeResponseBody) *DeleteInvitationCodeResponse
	GetBody() *DeleteInvitationCodeResponseBody
}

type DeleteInvitationCodeResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteInvitationCodeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteInvitationCodeResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteInvitationCodeResponse) GoString() string {
	return s.String()
}

func (s *DeleteInvitationCodeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteInvitationCodeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteInvitationCodeResponse) GetBody() *DeleteInvitationCodeResponseBody {
	return s.Body
}

func (s *DeleteInvitationCodeResponse) SetHeaders(v map[string]*string) *DeleteInvitationCodeResponse {
	s.Headers = v
	return s
}

func (s *DeleteInvitationCodeResponse) SetStatusCode(v int32) *DeleteInvitationCodeResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteInvitationCodeResponse) SetBody(v *DeleteInvitationCodeResponseBody) *DeleteInvitationCodeResponse {
	s.Body = v
	return s
}

func (s *DeleteInvitationCodeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
