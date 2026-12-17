// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateOptimizationProjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateOptimizationProjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateOptimizationProjectResponse
	GetStatusCode() *int32
	SetBody(v *UpdateOptimizationProjectResponseBody) *UpdateOptimizationProjectResponse
	GetBody() *UpdateOptimizationProjectResponseBody
}

type UpdateOptimizationProjectResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateOptimizationProjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateOptimizationProjectResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateOptimizationProjectResponse) GoString() string {
	return s.String()
}

func (s *UpdateOptimizationProjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateOptimizationProjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateOptimizationProjectResponse) GetBody() *UpdateOptimizationProjectResponseBody {
	return s.Body
}

func (s *UpdateOptimizationProjectResponse) SetHeaders(v map[string]*string) *UpdateOptimizationProjectResponse {
	s.Headers = v
	return s
}

func (s *UpdateOptimizationProjectResponse) SetStatusCode(v int32) *UpdateOptimizationProjectResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateOptimizationProjectResponse) SetBody(v *UpdateOptimizationProjectResponseBody) *UpdateOptimizationProjectResponse {
	s.Body = v
	return s
}

func (s *UpdateOptimizationProjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
