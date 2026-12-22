// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyProtectionModuleModeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyProtectionModuleModeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyProtectionModuleModeResponse
	GetStatusCode() *int32
	SetBody(v *ModifyProtectionModuleModeResponseBody) *ModifyProtectionModuleModeResponse
	GetBody() *ModifyProtectionModuleModeResponseBody
}

type ModifyProtectionModuleModeResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyProtectionModuleModeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyProtectionModuleModeResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyProtectionModuleModeResponse) GoString() string {
	return s.String()
}

func (s *ModifyProtectionModuleModeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyProtectionModuleModeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyProtectionModuleModeResponse) GetBody() *ModifyProtectionModuleModeResponseBody {
	return s.Body
}

func (s *ModifyProtectionModuleModeResponse) SetHeaders(v map[string]*string) *ModifyProtectionModuleModeResponse {
	s.Headers = v
	return s
}

func (s *ModifyProtectionModuleModeResponse) SetStatusCode(v int32) *ModifyProtectionModuleModeResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyProtectionModuleModeResponse) SetBody(v *ModifyProtectionModuleModeResponseBody) *ModifyProtectionModuleModeResponse {
	s.Body = v
	return s
}

func (s *ModifyProtectionModuleModeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
