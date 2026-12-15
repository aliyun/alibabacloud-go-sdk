// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateArchiveRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateArchiveRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateArchiveRuleResponse
	GetStatusCode() *int32
	SetBody(v *UpdateArchiveRuleResponseBody) *UpdateArchiveRuleResponse
	GetBody() *UpdateArchiveRuleResponseBody
}

type UpdateArchiveRuleResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateArchiveRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateArchiveRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateArchiveRuleResponse) GoString() string {
	return s.String()
}

func (s *UpdateArchiveRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateArchiveRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateArchiveRuleResponse) GetBody() *UpdateArchiveRuleResponseBody {
	return s.Body
}

func (s *UpdateArchiveRuleResponse) SetHeaders(v map[string]*string) *UpdateArchiveRuleResponse {
	s.Headers = v
	return s
}

func (s *UpdateArchiveRuleResponse) SetStatusCode(v int32) *UpdateArchiveRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateArchiveRuleResponse) SetBody(v *UpdateArchiveRuleResponseBody) *UpdateArchiveRuleResponse {
	s.Body = v
	return s
}

func (s *UpdateArchiveRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
