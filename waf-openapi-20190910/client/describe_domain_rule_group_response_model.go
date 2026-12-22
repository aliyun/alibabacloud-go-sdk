// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainRuleGroupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeDomainRuleGroupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeDomainRuleGroupResponse
	GetStatusCode() *int32
	SetBody(v *DescribeDomainRuleGroupResponseBody) *DescribeDomainRuleGroupResponse
	GetBody() *DescribeDomainRuleGroupResponseBody
}

type DescribeDomainRuleGroupResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeDomainRuleGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeDomainRuleGroupResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainRuleGroupResponse) GoString() string {
	return s.String()
}

func (s *DescribeDomainRuleGroupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeDomainRuleGroupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeDomainRuleGroupResponse) GetBody() *DescribeDomainRuleGroupResponseBody {
	return s.Body
}

func (s *DescribeDomainRuleGroupResponse) SetHeaders(v map[string]*string) *DescribeDomainRuleGroupResponse {
	s.Headers = v
	return s
}

func (s *DescribeDomainRuleGroupResponse) SetStatusCode(v int32) *DescribeDomainRuleGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeDomainRuleGroupResponse) SetBody(v *DescribeDomainRuleGroupResponseBody) *DescribeDomainRuleGroupResponse {
	s.Body = v
	return s
}

func (s *DescribeDomainRuleGroupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
