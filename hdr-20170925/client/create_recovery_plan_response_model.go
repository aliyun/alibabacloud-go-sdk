// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateRecoveryPlanResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateRecoveryPlanResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateRecoveryPlanResponse
	GetStatusCode() *int32
	SetBody(v *CreateRecoveryPlanResponseBody) *CreateRecoveryPlanResponse
	GetBody() *CreateRecoveryPlanResponseBody
}

type CreateRecoveryPlanResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateRecoveryPlanResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateRecoveryPlanResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateRecoveryPlanResponse) GoString() string {
	return s.String()
}

func (s *CreateRecoveryPlanResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateRecoveryPlanResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateRecoveryPlanResponse) GetBody() *CreateRecoveryPlanResponseBody {
	return s.Body
}

func (s *CreateRecoveryPlanResponse) SetHeaders(v map[string]*string) *CreateRecoveryPlanResponse {
	s.Headers = v
	return s
}

func (s *CreateRecoveryPlanResponse) SetStatusCode(v int32) *CreateRecoveryPlanResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateRecoveryPlanResponse) SetBody(v *CreateRecoveryPlanResponseBody) *CreateRecoveryPlanResponse {
	s.Body = v
	return s
}

func (s *CreateRecoveryPlanResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
