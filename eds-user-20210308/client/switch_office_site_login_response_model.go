// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSwitchOfficeSiteLoginResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SwitchOfficeSiteLoginResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SwitchOfficeSiteLoginResponse
	GetStatusCode() *int32
	SetBody(v *SwitchOfficeSiteLoginResponseBody) *SwitchOfficeSiteLoginResponse
	GetBody() *SwitchOfficeSiteLoginResponseBody
}

type SwitchOfficeSiteLoginResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SwitchOfficeSiteLoginResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SwitchOfficeSiteLoginResponse) String() string {
	return dara.Prettify(s)
}

func (s SwitchOfficeSiteLoginResponse) GoString() string {
	return s.String()
}

func (s *SwitchOfficeSiteLoginResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SwitchOfficeSiteLoginResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SwitchOfficeSiteLoginResponse) GetBody() *SwitchOfficeSiteLoginResponseBody {
	return s.Body
}

func (s *SwitchOfficeSiteLoginResponse) SetHeaders(v map[string]*string) *SwitchOfficeSiteLoginResponse {
	s.Headers = v
	return s
}

func (s *SwitchOfficeSiteLoginResponse) SetStatusCode(v int32) *SwitchOfficeSiteLoginResponse {
	s.StatusCode = &v
	return s
}

func (s *SwitchOfficeSiteLoginResponse) SetBody(v *SwitchOfficeSiteLoginResponseBody) *SwitchOfficeSiteLoginResponse {
	s.Body = v
	return s
}

func (s *SwitchOfficeSiteLoginResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
