// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListOptimizationProjectsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListOptimizationProjectsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListOptimizationProjectsResponse
	GetStatusCode() *int32
	SetBody(v *ListOptimizationProjectsResponseBody) *ListOptimizationProjectsResponse
	GetBody() *ListOptimizationProjectsResponseBody
}

type ListOptimizationProjectsResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListOptimizationProjectsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListOptimizationProjectsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListOptimizationProjectsResponse) GoString() string {
	return s.String()
}

func (s *ListOptimizationProjectsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListOptimizationProjectsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListOptimizationProjectsResponse) GetBody() *ListOptimizationProjectsResponseBody {
	return s.Body
}

func (s *ListOptimizationProjectsResponse) SetHeaders(v map[string]*string) *ListOptimizationProjectsResponse {
	s.Headers = v
	return s
}

func (s *ListOptimizationProjectsResponse) SetStatusCode(v int32) *ListOptimizationProjectsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListOptimizationProjectsResponse) SetBody(v *ListOptimizationProjectsResponseBody) *ListOptimizationProjectsResponse {
	s.Body = v
	return s
}

func (s *ListOptimizationProjectsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
