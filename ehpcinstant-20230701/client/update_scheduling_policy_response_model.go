// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSchedulingPolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateSchedulingPolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateSchedulingPolicyResponse
	GetStatusCode() *int32
	SetBody(v *UpdateSchedulingPolicyResponseBody) *UpdateSchedulingPolicyResponse
	GetBody() *UpdateSchedulingPolicyResponseBody
}

type UpdateSchedulingPolicyResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateSchedulingPolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateSchedulingPolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateSchedulingPolicyResponse) GoString() string {
	return s.String()
}

func (s *UpdateSchedulingPolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateSchedulingPolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateSchedulingPolicyResponse) GetBody() *UpdateSchedulingPolicyResponseBody {
	return s.Body
}

func (s *UpdateSchedulingPolicyResponse) SetHeaders(v map[string]*string) *UpdateSchedulingPolicyResponse {
	s.Headers = v
	return s
}

func (s *UpdateSchedulingPolicyResponse) SetStatusCode(v int32) *UpdateSchedulingPolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateSchedulingPolicyResponse) SetBody(v *UpdateSchedulingPolicyResponseBody) *UpdateSchedulingPolicyResponse {
	s.Body = v
	return s
}

func (s *UpdateSchedulingPolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
