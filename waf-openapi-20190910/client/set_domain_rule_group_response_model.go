// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetDomainRuleGroupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SetDomainRuleGroupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SetDomainRuleGroupResponse
	GetStatusCode() *int32
	SetBody(v *SetDomainRuleGroupResponseBody) *SetDomainRuleGroupResponse
	GetBody() *SetDomainRuleGroupResponseBody
}

type SetDomainRuleGroupResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SetDomainRuleGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SetDomainRuleGroupResponse) String() string {
	return dara.Prettify(s)
}

func (s SetDomainRuleGroupResponse) GoString() string {
	return s.String()
}

func (s *SetDomainRuleGroupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SetDomainRuleGroupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SetDomainRuleGroupResponse) GetBody() *SetDomainRuleGroupResponseBody {
	return s.Body
}

func (s *SetDomainRuleGroupResponse) SetHeaders(v map[string]*string) *SetDomainRuleGroupResponse {
	s.Headers = v
	return s
}

func (s *SetDomainRuleGroupResponse) SetStatusCode(v int32) *SetDomainRuleGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *SetDomainRuleGroupResponse) SetBody(v *SetDomainRuleGroupResponseBody) *SetDomainRuleGroupResponse {
	s.Body = v
	return s
}

func (s *SetDomainRuleGroupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
