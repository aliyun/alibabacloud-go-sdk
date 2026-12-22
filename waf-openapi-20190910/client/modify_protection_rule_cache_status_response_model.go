// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyProtectionRuleCacheStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyProtectionRuleCacheStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyProtectionRuleCacheStatusResponse
	GetStatusCode() *int32
	SetBody(v *ModifyProtectionRuleCacheStatusResponseBody) *ModifyProtectionRuleCacheStatusResponse
	GetBody() *ModifyProtectionRuleCacheStatusResponseBody
}

type ModifyProtectionRuleCacheStatusResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyProtectionRuleCacheStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyProtectionRuleCacheStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyProtectionRuleCacheStatusResponse) GoString() string {
	return s.String()
}

func (s *ModifyProtectionRuleCacheStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyProtectionRuleCacheStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyProtectionRuleCacheStatusResponse) GetBody() *ModifyProtectionRuleCacheStatusResponseBody {
	return s.Body
}

func (s *ModifyProtectionRuleCacheStatusResponse) SetHeaders(v map[string]*string) *ModifyProtectionRuleCacheStatusResponse {
	s.Headers = v
	return s
}

func (s *ModifyProtectionRuleCacheStatusResponse) SetStatusCode(v int32) *ModifyProtectionRuleCacheStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyProtectionRuleCacheStatusResponse) SetBody(v *ModifyProtectionRuleCacheStatusResponseBody) *ModifyProtectionRuleCacheStatusResponse {
	s.Body = v
	return s
}

func (s *ModifyProtectionRuleCacheStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
