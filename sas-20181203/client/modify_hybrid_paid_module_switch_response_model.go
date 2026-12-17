// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyHybridPaidModuleSwitchResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyHybridPaidModuleSwitchResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyHybridPaidModuleSwitchResponse
	GetStatusCode() *int32
	SetBody(v *ModifyHybridPaidModuleSwitchResponseBody) *ModifyHybridPaidModuleSwitchResponse
	GetBody() *ModifyHybridPaidModuleSwitchResponseBody
}

type ModifyHybridPaidModuleSwitchResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyHybridPaidModuleSwitchResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyHybridPaidModuleSwitchResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyHybridPaidModuleSwitchResponse) GoString() string {
	return s.String()
}

func (s *ModifyHybridPaidModuleSwitchResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyHybridPaidModuleSwitchResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyHybridPaidModuleSwitchResponse) GetBody() *ModifyHybridPaidModuleSwitchResponseBody {
	return s.Body
}

func (s *ModifyHybridPaidModuleSwitchResponse) SetHeaders(v map[string]*string) *ModifyHybridPaidModuleSwitchResponse {
	s.Headers = v
	return s
}

func (s *ModifyHybridPaidModuleSwitchResponse) SetStatusCode(v int32) *ModifyHybridPaidModuleSwitchResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyHybridPaidModuleSwitchResponse) SetBody(v *ModifyHybridPaidModuleSwitchResponseBody) *ModifyHybridPaidModuleSwitchResponse {
	s.Body = v
	return s
}

func (s *ModifyHybridPaidModuleSwitchResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
