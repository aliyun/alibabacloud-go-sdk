// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyProtectionModuleStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyProtectionModuleStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyProtectionModuleStatusResponse
	GetStatusCode() *int32
	SetBody(v *ModifyProtectionModuleStatusResponseBody) *ModifyProtectionModuleStatusResponse
	GetBody() *ModifyProtectionModuleStatusResponseBody
}

type ModifyProtectionModuleStatusResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyProtectionModuleStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyProtectionModuleStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyProtectionModuleStatusResponse) GoString() string {
	return s.String()
}

func (s *ModifyProtectionModuleStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyProtectionModuleStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyProtectionModuleStatusResponse) GetBody() *ModifyProtectionModuleStatusResponseBody {
	return s.Body
}

func (s *ModifyProtectionModuleStatusResponse) SetHeaders(v map[string]*string) *ModifyProtectionModuleStatusResponse {
	s.Headers = v
	return s
}

func (s *ModifyProtectionModuleStatusResponse) SetStatusCode(v int32) *ModifyProtectionModuleStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyProtectionModuleStatusResponse) SetBody(v *ModifyProtectionModuleStatusResponseBody) *ModifyProtectionModuleStatusResponse {
	s.Body = v
	return s
}

func (s *ModifyProtectionModuleStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
