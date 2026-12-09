// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSchedulingPolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateSchedulingPolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateSchedulingPolicyResponse
	GetStatusCode() *int32
	SetBody(v *CreateSchedulingPolicyResponseBody) *CreateSchedulingPolicyResponse
	GetBody() *CreateSchedulingPolicyResponseBody
}

type CreateSchedulingPolicyResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateSchedulingPolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateSchedulingPolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateSchedulingPolicyResponse) GoString() string {
	return s.String()
}

func (s *CreateSchedulingPolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateSchedulingPolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateSchedulingPolicyResponse) GetBody() *CreateSchedulingPolicyResponseBody {
	return s.Body
}

func (s *CreateSchedulingPolicyResponse) SetHeaders(v map[string]*string) *CreateSchedulingPolicyResponse {
	s.Headers = v
	return s
}

func (s *CreateSchedulingPolicyResponse) SetStatusCode(v int32) *CreateSchedulingPolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateSchedulingPolicyResponse) SetBody(v *CreateSchedulingPolicyResponseBody) *CreateSchedulingPolicyResponse {
	s.Body = v
	return s
}

func (s *CreateSchedulingPolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
