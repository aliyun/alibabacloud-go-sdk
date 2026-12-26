// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyLogAutoScalePolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyLogAutoScalePolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyLogAutoScalePolicyResponse
	GetStatusCode() *int32
	SetBody(v *ModifyLogAutoScalePolicyResponseBody) *ModifyLogAutoScalePolicyResponse
	GetBody() *ModifyLogAutoScalePolicyResponseBody
}

type ModifyLogAutoScalePolicyResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyLogAutoScalePolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyLogAutoScalePolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyLogAutoScalePolicyResponse) GoString() string {
	return s.String()
}

func (s *ModifyLogAutoScalePolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyLogAutoScalePolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyLogAutoScalePolicyResponse) GetBody() *ModifyLogAutoScalePolicyResponseBody {
	return s.Body
}

func (s *ModifyLogAutoScalePolicyResponse) SetHeaders(v map[string]*string) *ModifyLogAutoScalePolicyResponse {
	s.Headers = v
	return s
}

func (s *ModifyLogAutoScalePolicyResponse) SetStatusCode(v int32) *ModifyLogAutoScalePolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyLogAutoScalePolicyResponse) SetBody(v *ModifyLogAutoScalePolicyResponseBody) *ModifyLogAutoScalePolicyResponse {
	s.Body = v
	return s
}

func (s *ModifyLogAutoScalePolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
