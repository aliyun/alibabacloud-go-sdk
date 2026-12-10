// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAlertEventIntegrationPoliciesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAlertEventIntegrationPoliciesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAlertEventIntegrationPoliciesResponse
	GetStatusCode() *int32
	SetBody(v *ListAlertEventIntegrationPoliciesResponseBody) *ListAlertEventIntegrationPoliciesResponse
	GetBody() *ListAlertEventIntegrationPoliciesResponseBody
}

type ListAlertEventIntegrationPoliciesResponse struct {
	Headers    map[string]*string                             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAlertEventIntegrationPoliciesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAlertEventIntegrationPoliciesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAlertEventIntegrationPoliciesResponse) GoString() string {
	return s.String()
}

func (s *ListAlertEventIntegrationPoliciesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAlertEventIntegrationPoliciesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAlertEventIntegrationPoliciesResponse) GetBody() *ListAlertEventIntegrationPoliciesResponseBody {
	return s.Body
}

func (s *ListAlertEventIntegrationPoliciesResponse) SetHeaders(v map[string]*string) *ListAlertEventIntegrationPoliciesResponse {
	s.Headers = v
	return s
}

func (s *ListAlertEventIntegrationPoliciesResponse) SetStatusCode(v int32) *ListAlertEventIntegrationPoliciesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAlertEventIntegrationPoliciesResponse) SetBody(v *ListAlertEventIntegrationPoliciesResponseBody) *ListAlertEventIntegrationPoliciesResponse {
	s.Body = v
	return s
}

func (s *ListAlertEventIntegrationPoliciesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
