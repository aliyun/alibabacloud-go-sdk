// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAttackSurfaceBillingStatisticsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAttackSurfaceBillingStatisticsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAttackSurfaceBillingStatisticsResponse
	GetStatusCode() *int32
	SetBody(v *GetAttackSurfaceBillingStatisticsResponseBody) *GetAttackSurfaceBillingStatisticsResponse
	GetBody() *GetAttackSurfaceBillingStatisticsResponseBody
}

type GetAttackSurfaceBillingStatisticsResponse struct {
	Headers    map[string]*string                             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAttackSurfaceBillingStatisticsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAttackSurfaceBillingStatisticsResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAttackSurfaceBillingStatisticsResponse) GoString() string {
	return s.String()
}

func (s *GetAttackSurfaceBillingStatisticsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAttackSurfaceBillingStatisticsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAttackSurfaceBillingStatisticsResponse) GetBody() *GetAttackSurfaceBillingStatisticsResponseBody {
	return s.Body
}

func (s *GetAttackSurfaceBillingStatisticsResponse) SetHeaders(v map[string]*string) *GetAttackSurfaceBillingStatisticsResponse {
	s.Headers = v
	return s
}

func (s *GetAttackSurfaceBillingStatisticsResponse) SetStatusCode(v int32) *GetAttackSurfaceBillingStatisticsResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAttackSurfaceBillingStatisticsResponse) SetBody(v *GetAttackSurfaceBillingStatisticsResponseBody) *GetAttackSurfaceBillingStatisticsResponse {
	s.Body = v
	return s
}

func (s *GetAttackSurfaceBillingStatisticsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
