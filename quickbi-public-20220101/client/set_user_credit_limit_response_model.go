// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetUserCreditLimitResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SetUserCreditLimitResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SetUserCreditLimitResponse
	GetStatusCode() *int32
	SetBody(v *SetUserCreditLimitResponseBody) *SetUserCreditLimitResponse
	GetBody() *SetUserCreditLimitResponseBody
}

type SetUserCreditLimitResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SetUserCreditLimitResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SetUserCreditLimitResponse) String() string {
	return dara.Prettify(s)
}

func (s SetUserCreditLimitResponse) GoString() string {
	return s.String()
}

func (s *SetUserCreditLimitResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SetUserCreditLimitResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SetUserCreditLimitResponse) GetBody() *SetUserCreditLimitResponseBody {
	return s.Body
}

func (s *SetUserCreditLimitResponse) SetHeaders(v map[string]*string) *SetUserCreditLimitResponse {
	s.Headers = v
	return s
}

func (s *SetUserCreditLimitResponse) SetStatusCode(v int32) *SetUserCreditLimitResponse {
	s.StatusCode = &v
	return s
}

func (s *SetUserCreditLimitResponse) SetBody(v *SetUserCreditLimitResponseBody) *SetUserCreditLimitResponse {
	s.Body = v
	return s
}

func (s *SetUserCreditLimitResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
