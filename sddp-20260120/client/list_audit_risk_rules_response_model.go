// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAuditRiskRulesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAuditRiskRulesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAuditRiskRulesResponse
	GetStatusCode() *int32
	SetBody(v *ListAuditRiskRulesResponseBody) *ListAuditRiskRulesResponse
	GetBody() *ListAuditRiskRulesResponseBody
}

type ListAuditRiskRulesResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAuditRiskRulesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAuditRiskRulesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAuditRiskRulesResponse) GoString() string {
	return s.String()
}

func (s *ListAuditRiskRulesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAuditRiskRulesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAuditRiskRulesResponse) GetBody() *ListAuditRiskRulesResponseBody {
	return s.Body
}

func (s *ListAuditRiskRulesResponse) SetHeaders(v map[string]*string) *ListAuditRiskRulesResponse {
	s.Headers = v
	return s
}

func (s *ListAuditRiskRulesResponse) SetStatusCode(v int32) *ListAuditRiskRulesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAuditRiskRulesResponse) SetBody(v *ListAuditRiskRulesResponseBody) *ListAuditRiskRulesResponse {
	s.Body = v
	return s
}

func (s *ListAuditRiskRulesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
