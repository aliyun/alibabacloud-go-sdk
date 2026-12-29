// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGatewayQuotaRuleSubjectPackageOperationsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListGatewayQuotaRuleSubjectPackageOperationsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListGatewayQuotaRuleSubjectPackageOperationsResponse
	GetStatusCode() *int32
	SetBody(v *ListGatewayQuotaRuleSubjectPackageOperationsResponseBody) *ListGatewayQuotaRuleSubjectPackageOperationsResponse
	GetBody() *ListGatewayQuotaRuleSubjectPackageOperationsResponseBody
}

type ListGatewayQuotaRuleSubjectPackageOperationsResponse struct {
	Headers    map[string]*string                                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListGatewayQuotaRuleSubjectPackageOperationsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListGatewayQuotaRuleSubjectPackageOperationsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListGatewayQuotaRuleSubjectPackageOperationsResponse) GoString() string {
	return s.String()
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponse) GetBody() *ListGatewayQuotaRuleSubjectPackageOperationsResponseBody {
	return s.Body
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponse) SetHeaders(v map[string]*string) *ListGatewayQuotaRuleSubjectPackageOperationsResponse {
	s.Headers = v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponse) SetStatusCode(v int32) *ListGatewayQuotaRuleSubjectPackageOperationsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponse) SetBody(v *ListGatewayQuotaRuleSubjectPackageOperationsResponseBody) *ListGatewayQuotaRuleSubjectPackageOperationsResponse {
	s.Body = v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
