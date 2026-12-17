// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCustomerInvitationListResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetCustomerInvitationListResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetCustomerInvitationListResponse
	GetStatusCode() *int32
	SetBody(v *GetCustomerInvitationListResponseBody) *GetCustomerInvitationListResponse
	GetBody() *GetCustomerInvitationListResponseBody
}

type GetCustomerInvitationListResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetCustomerInvitationListResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetCustomerInvitationListResponse) String() string {
	return dara.Prettify(s)
}

func (s GetCustomerInvitationListResponse) GoString() string {
	return s.String()
}

func (s *GetCustomerInvitationListResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetCustomerInvitationListResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetCustomerInvitationListResponse) GetBody() *GetCustomerInvitationListResponseBody {
	return s.Body
}

func (s *GetCustomerInvitationListResponse) SetHeaders(v map[string]*string) *GetCustomerInvitationListResponse {
	s.Headers = v
	return s
}

func (s *GetCustomerInvitationListResponse) SetStatusCode(v int32) *GetCustomerInvitationListResponse {
	s.StatusCode = &v
	return s
}

func (s *GetCustomerInvitationListResponse) SetBody(v *GetCustomerInvitationListResponseBody) *GetCustomerInvitationListResponse {
	s.Body = v
	return s
}

func (s *GetCustomerInvitationListResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
