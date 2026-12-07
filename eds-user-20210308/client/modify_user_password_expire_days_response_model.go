// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyUserPasswordExpireDaysResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyUserPasswordExpireDaysResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyUserPasswordExpireDaysResponse
	GetStatusCode() *int32
	SetBody(v *ModifyUserPasswordExpireDaysResponseBody) *ModifyUserPasswordExpireDaysResponse
	GetBody() *ModifyUserPasswordExpireDaysResponseBody
}

type ModifyUserPasswordExpireDaysResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyUserPasswordExpireDaysResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyUserPasswordExpireDaysResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyUserPasswordExpireDaysResponse) GoString() string {
	return s.String()
}

func (s *ModifyUserPasswordExpireDaysResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyUserPasswordExpireDaysResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyUserPasswordExpireDaysResponse) GetBody() *ModifyUserPasswordExpireDaysResponseBody {
	return s.Body
}

func (s *ModifyUserPasswordExpireDaysResponse) SetHeaders(v map[string]*string) *ModifyUserPasswordExpireDaysResponse {
	s.Headers = v
	return s
}

func (s *ModifyUserPasswordExpireDaysResponse) SetStatusCode(v int32) *ModifyUserPasswordExpireDaysResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyUserPasswordExpireDaysResponse) SetBody(v *ModifyUserPasswordExpireDaysResponseBody) *ModifyUserPasswordExpireDaysResponse {
	s.Body = v
	return s
}

func (s *ModifyUserPasswordExpireDaysResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
