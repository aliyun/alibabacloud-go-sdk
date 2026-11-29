// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateEvaluatorVersionStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateEvaluatorVersionStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateEvaluatorVersionStatusResponse
	GetStatusCode() *int32
	SetBody(v *UpdateEvaluatorVersionStatusResponseBody) *UpdateEvaluatorVersionStatusResponse
	GetBody() *UpdateEvaluatorVersionStatusResponseBody
}

type UpdateEvaluatorVersionStatusResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateEvaluatorVersionStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateEvaluatorVersionStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateEvaluatorVersionStatusResponse) GoString() string {
	return s.String()
}

func (s *UpdateEvaluatorVersionStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateEvaluatorVersionStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateEvaluatorVersionStatusResponse) GetBody() *UpdateEvaluatorVersionStatusResponseBody {
	return s.Body
}

func (s *UpdateEvaluatorVersionStatusResponse) SetHeaders(v map[string]*string) *UpdateEvaluatorVersionStatusResponse {
	s.Headers = v
	return s
}

func (s *UpdateEvaluatorVersionStatusResponse) SetStatusCode(v int32) *UpdateEvaluatorVersionStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateEvaluatorVersionStatusResponse) SetBody(v *UpdateEvaluatorVersionStatusResponseBody) *UpdateEvaluatorVersionStatusResponse {
	s.Body = v
	return s
}

func (s *UpdateEvaluatorVersionStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
