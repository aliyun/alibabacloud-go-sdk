// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteOptimizationProjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteOptimizationProjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteOptimizationProjectResponse
	GetStatusCode() *int32
	SetBody(v *DeleteOptimizationProjectResponseBody) *DeleteOptimizationProjectResponse
	GetBody() *DeleteOptimizationProjectResponseBody
}

type DeleteOptimizationProjectResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteOptimizationProjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteOptimizationProjectResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteOptimizationProjectResponse) GoString() string {
	return s.String()
}

func (s *DeleteOptimizationProjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteOptimizationProjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteOptimizationProjectResponse) GetBody() *DeleteOptimizationProjectResponseBody {
	return s.Body
}

func (s *DeleteOptimizationProjectResponse) SetHeaders(v map[string]*string) *DeleteOptimizationProjectResponse {
	s.Headers = v
	return s
}

func (s *DeleteOptimizationProjectResponse) SetStatusCode(v int32) *DeleteOptimizationProjectResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteOptimizationProjectResponse) SetBody(v *DeleteOptimizationProjectResponseBody) *DeleteOptimizationProjectResponse {
	s.Body = v
	return s
}

func (s *DeleteOptimizationProjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
