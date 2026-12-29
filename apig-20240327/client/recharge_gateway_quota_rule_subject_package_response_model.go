// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRechargeGatewayQuotaRuleSubjectPackageResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RechargeGatewayQuotaRuleSubjectPackageResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RechargeGatewayQuotaRuleSubjectPackageResponse
	GetStatusCode() *int32
	SetBody(v *RechargeGatewayQuotaRuleSubjectPackageResponseBody) *RechargeGatewayQuotaRuleSubjectPackageResponse
	GetBody() *RechargeGatewayQuotaRuleSubjectPackageResponseBody
}

type RechargeGatewayQuotaRuleSubjectPackageResponse struct {
	Headers    map[string]*string                                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RechargeGatewayQuotaRuleSubjectPackageResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RechargeGatewayQuotaRuleSubjectPackageResponse) String() string {
	return dara.Prettify(s)
}

func (s RechargeGatewayQuotaRuleSubjectPackageResponse) GoString() string {
	return s.String()
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponse) GetBody() *RechargeGatewayQuotaRuleSubjectPackageResponseBody {
	return s.Body
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponse) SetHeaders(v map[string]*string) *RechargeGatewayQuotaRuleSubjectPackageResponse {
	s.Headers = v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponse) SetStatusCode(v int32) *RechargeGatewayQuotaRuleSubjectPackageResponse {
	s.StatusCode = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponse) SetBody(v *RechargeGatewayQuotaRuleSubjectPackageResponseBody) *RechargeGatewayQuotaRuleSubjectPackageResponse {
	s.Body = v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
