// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateUserTicketResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateUserTicketResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateUserTicketResponse
	GetStatusCode() *int32
	SetBody(v *CreateUserTicketResponseBody) *CreateUserTicketResponse
	GetBody() *CreateUserTicketResponseBody
}

type CreateUserTicketResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateUserTicketResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateUserTicketResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateUserTicketResponse) GoString() string {
	return s.String()
}

func (s *CreateUserTicketResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateUserTicketResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateUserTicketResponse) GetBody() *CreateUserTicketResponseBody {
	return s.Body
}

func (s *CreateUserTicketResponse) SetHeaders(v map[string]*string) *CreateUserTicketResponse {
	s.Headers = v
	return s
}

func (s *CreateUserTicketResponse) SetStatusCode(v int32) *CreateUserTicketResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateUserTicketResponse) SetBody(v *CreateUserTicketResponseBody) *CreateUserTicketResponse {
	s.Body = v
	return s
}

func (s *CreateUserTicketResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
