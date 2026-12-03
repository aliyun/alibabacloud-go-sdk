// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteRecoveryPlanResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteRecoveryPlanResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteRecoveryPlanResponse
	GetStatusCode() *int32
	SetBody(v *DeleteRecoveryPlanResponseBody) *DeleteRecoveryPlanResponse
	GetBody() *DeleteRecoveryPlanResponseBody
}

type DeleteRecoveryPlanResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteRecoveryPlanResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteRecoveryPlanResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteRecoveryPlanResponse) GoString() string {
	return s.String()
}

func (s *DeleteRecoveryPlanResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteRecoveryPlanResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteRecoveryPlanResponse) GetBody() *DeleteRecoveryPlanResponseBody {
	return s.Body
}

func (s *DeleteRecoveryPlanResponse) SetHeaders(v map[string]*string) *DeleteRecoveryPlanResponse {
	s.Headers = v
	return s
}

func (s *DeleteRecoveryPlanResponse) SetStatusCode(v int32) *DeleteRecoveryPlanResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteRecoveryPlanResponse) SetBody(v *DeleteRecoveryPlanResponseBody) *DeleteRecoveryPlanResponse {
	s.Body = v
	return s
}

func (s *DeleteRecoveryPlanResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
