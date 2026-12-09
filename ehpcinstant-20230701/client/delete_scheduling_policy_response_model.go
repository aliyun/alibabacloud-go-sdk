// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSchedulingPolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteSchedulingPolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteSchedulingPolicyResponse
	GetStatusCode() *int32
	SetBody(v *DeleteSchedulingPolicyResponseBody) *DeleteSchedulingPolicyResponse
	GetBody() *DeleteSchedulingPolicyResponseBody
}

type DeleteSchedulingPolicyResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteSchedulingPolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteSchedulingPolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteSchedulingPolicyResponse) GoString() string {
	return s.String()
}

func (s *DeleteSchedulingPolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteSchedulingPolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteSchedulingPolicyResponse) GetBody() *DeleteSchedulingPolicyResponseBody {
	return s.Body
}

func (s *DeleteSchedulingPolicyResponse) SetHeaders(v map[string]*string) *DeleteSchedulingPolicyResponse {
	s.Headers = v
	return s
}

func (s *DeleteSchedulingPolicyResponse) SetStatusCode(v int32) *DeleteSchedulingPolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteSchedulingPolicyResponse) SetBody(v *DeleteSchedulingPolicyResponseBody) *DeleteSchedulingPolicyResponse {
	s.Body = v
	return s
}

func (s *DeleteSchedulingPolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
