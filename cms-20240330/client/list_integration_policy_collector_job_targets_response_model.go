// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIntegrationPolicyCollectorJobTargetsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListIntegrationPolicyCollectorJobTargetsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListIntegrationPolicyCollectorJobTargetsResponse
	GetStatusCode() *int32
	SetBody(v *ListIntegrationPolicyCollectorJobTargetsResponseBody) *ListIntegrationPolicyCollectorJobTargetsResponse
	GetBody() *ListIntegrationPolicyCollectorJobTargetsResponseBody
}

type ListIntegrationPolicyCollectorJobTargetsResponse struct {
	Headers    map[string]*string                                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListIntegrationPolicyCollectorJobTargetsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListIntegrationPolicyCollectorJobTargetsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListIntegrationPolicyCollectorJobTargetsResponse) GoString() string {
	return s.String()
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponse) GetBody() *ListIntegrationPolicyCollectorJobTargetsResponseBody {
	return s.Body
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponse) SetHeaders(v map[string]*string) *ListIntegrationPolicyCollectorJobTargetsResponse {
	s.Headers = v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponse) SetStatusCode(v int32) *ListIntegrationPolicyCollectorJobTargetsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponse) SetBody(v *ListIntegrationPolicyCollectorJobTargetsResponseBody) *ListIntegrationPolicyCollectorJobTargetsResponse {
	s.Body = v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
