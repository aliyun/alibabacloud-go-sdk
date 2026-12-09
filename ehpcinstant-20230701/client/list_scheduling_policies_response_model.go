// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSchedulingPoliciesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListSchedulingPoliciesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListSchedulingPoliciesResponse
	GetStatusCode() *int32
	SetBody(v *ListSchedulingPoliciesResponseBody) *ListSchedulingPoliciesResponse
	GetBody() *ListSchedulingPoliciesResponseBody
}

type ListSchedulingPoliciesResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListSchedulingPoliciesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListSchedulingPoliciesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListSchedulingPoliciesResponse) GoString() string {
	return s.String()
}

func (s *ListSchedulingPoliciesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListSchedulingPoliciesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListSchedulingPoliciesResponse) GetBody() *ListSchedulingPoliciesResponseBody {
	return s.Body
}

func (s *ListSchedulingPoliciesResponse) SetHeaders(v map[string]*string) *ListSchedulingPoliciesResponse {
	s.Headers = v
	return s
}

func (s *ListSchedulingPoliciesResponse) SetStatusCode(v int32) *ListSchedulingPoliciesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListSchedulingPoliciesResponse) SetBody(v *ListSchedulingPoliciesResponseBody) *ListSchedulingPoliciesResponse {
	s.Body = v
	return s
}

func (s *ListSchedulingPoliciesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
