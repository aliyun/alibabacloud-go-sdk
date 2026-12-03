// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyUserLoginPolicyOrderResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyUserLoginPolicyOrderResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyUserLoginPolicyOrderResponse
	GetStatusCode() *int32
	SetBody(v *ModifyUserLoginPolicyOrderResponseBody) *ModifyUserLoginPolicyOrderResponse
	GetBody() *ModifyUserLoginPolicyOrderResponseBody
}

type ModifyUserLoginPolicyOrderResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyUserLoginPolicyOrderResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyUserLoginPolicyOrderResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyUserLoginPolicyOrderResponse) GoString() string {
	return s.String()
}

func (s *ModifyUserLoginPolicyOrderResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyUserLoginPolicyOrderResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyUserLoginPolicyOrderResponse) GetBody() *ModifyUserLoginPolicyOrderResponseBody {
	return s.Body
}

func (s *ModifyUserLoginPolicyOrderResponse) SetHeaders(v map[string]*string) *ModifyUserLoginPolicyOrderResponse {
	s.Headers = v
	return s
}

func (s *ModifyUserLoginPolicyOrderResponse) SetStatusCode(v int32) *ModifyUserLoginPolicyOrderResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyUserLoginPolicyOrderResponse) SetBody(v *ModifyUserLoginPolicyOrderResponseBody) *ModifyUserLoginPolicyOrderResponse {
	s.Body = v
	return s
}

func (s *ModifyUserLoginPolicyOrderResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
