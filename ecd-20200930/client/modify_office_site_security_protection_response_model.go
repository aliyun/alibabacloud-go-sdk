// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyOfficeSiteSecurityProtectionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyOfficeSiteSecurityProtectionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyOfficeSiteSecurityProtectionResponse
	GetStatusCode() *int32
	SetBody(v *ModifyOfficeSiteSecurityProtectionResponseBody) *ModifyOfficeSiteSecurityProtectionResponse
	GetBody() *ModifyOfficeSiteSecurityProtectionResponseBody
}

type ModifyOfficeSiteSecurityProtectionResponse struct {
	Headers    map[string]*string                              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyOfficeSiteSecurityProtectionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyOfficeSiteSecurityProtectionResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyOfficeSiteSecurityProtectionResponse) GoString() string {
	return s.String()
}

func (s *ModifyOfficeSiteSecurityProtectionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyOfficeSiteSecurityProtectionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyOfficeSiteSecurityProtectionResponse) GetBody() *ModifyOfficeSiteSecurityProtectionResponseBody {
	return s.Body
}

func (s *ModifyOfficeSiteSecurityProtectionResponse) SetHeaders(v map[string]*string) *ModifyOfficeSiteSecurityProtectionResponse {
	s.Headers = v
	return s
}

func (s *ModifyOfficeSiteSecurityProtectionResponse) SetStatusCode(v int32) *ModifyOfficeSiteSecurityProtectionResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyOfficeSiteSecurityProtectionResponse) SetBody(v *ModifyOfficeSiteSecurityProtectionResponseBody) *ModifyOfficeSiteSecurityProtectionResponse {
	s.Body = v
	return s
}

func (s *ModifyOfficeSiteSecurityProtectionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
