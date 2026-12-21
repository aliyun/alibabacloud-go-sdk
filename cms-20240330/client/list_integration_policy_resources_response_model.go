// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIntegrationPolicyResourcesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListIntegrationPolicyResourcesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListIntegrationPolicyResourcesResponse
	GetStatusCode() *int32
	SetBody(v *ListIntegrationPolicyResourcesResponseBody) *ListIntegrationPolicyResourcesResponse
	GetBody() *ListIntegrationPolicyResourcesResponseBody
}

type ListIntegrationPolicyResourcesResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListIntegrationPolicyResourcesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListIntegrationPolicyResourcesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListIntegrationPolicyResourcesResponse) GoString() string {
	return s.String()
}

func (s *ListIntegrationPolicyResourcesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListIntegrationPolicyResourcesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListIntegrationPolicyResourcesResponse) GetBody() *ListIntegrationPolicyResourcesResponseBody {
	return s.Body
}

func (s *ListIntegrationPolicyResourcesResponse) SetHeaders(v map[string]*string) *ListIntegrationPolicyResourcesResponse {
	s.Headers = v
	return s
}

func (s *ListIntegrationPolicyResourcesResponse) SetStatusCode(v int32) *ListIntegrationPolicyResourcesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListIntegrationPolicyResourcesResponse) SetBody(v *ListIntegrationPolicyResourcesResponseBody) *ListIntegrationPolicyResourcesResponse {
	s.Body = v
	return s
}

func (s *ListIntegrationPolicyResourcesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
