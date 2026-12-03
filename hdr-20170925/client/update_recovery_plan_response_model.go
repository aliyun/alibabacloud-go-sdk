// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateRecoveryPlanResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateRecoveryPlanResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateRecoveryPlanResponse
	GetStatusCode() *int32
	SetBody(v *UpdateRecoveryPlanResponseBody) *UpdateRecoveryPlanResponse
	GetBody() *UpdateRecoveryPlanResponseBody
}

type UpdateRecoveryPlanResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateRecoveryPlanResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateRecoveryPlanResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateRecoveryPlanResponse) GoString() string {
	return s.String()
}

func (s *UpdateRecoveryPlanResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateRecoveryPlanResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateRecoveryPlanResponse) GetBody() *UpdateRecoveryPlanResponseBody {
	return s.Body
}

func (s *UpdateRecoveryPlanResponse) SetHeaders(v map[string]*string) *UpdateRecoveryPlanResponse {
	s.Headers = v
	return s
}

func (s *UpdateRecoveryPlanResponse) SetStatusCode(v int32) *UpdateRecoveryPlanResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateRecoveryPlanResponse) SetBody(v *UpdateRecoveryPlanResponseBody) *UpdateRecoveryPlanResponse {
	s.Body = v
	return s
}

func (s *UpdateRecoveryPlanResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
