// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateOptimizationProjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateOptimizationProjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateOptimizationProjectResponse
	GetStatusCode() *int32
	SetBody(v *CreateOptimizationProjectResponseBody) *CreateOptimizationProjectResponse
	GetBody() *CreateOptimizationProjectResponseBody
}

type CreateOptimizationProjectResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateOptimizationProjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateOptimizationProjectResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateOptimizationProjectResponse) GoString() string {
	return s.String()
}

func (s *CreateOptimizationProjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateOptimizationProjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateOptimizationProjectResponse) GetBody() *CreateOptimizationProjectResponseBody {
	return s.Body
}

func (s *CreateOptimizationProjectResponse) SetHeaders(v map[string]*string) *CreateOptimizationProjectResponse {
	s.Headers = v
	return s
}

func (s *CreateOptimizationProjectResponse) SetStatusCode(v int32) *CreateOptimizationProjectResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateOptimizationProjectResponse) SetBody(v *CreateOptimizationProjectResponseBody) *CreateOptimizationProjectResponse {
	s.Body = v
	return s
}

func (s *CreateOptimizationProjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
