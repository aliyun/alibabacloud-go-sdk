// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOptimizationProjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetOptimizationProjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetOptimizationProjectResponse
	GetStatusCode() *int32
	SetBody(v *GetOptimizationProjectResponseBody) *GetOptimizationProjectResponse
	GetBody() *GetOptimizationProjectResponseBody
}

type GetOptimizationProjectResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetOptimizationProjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetOptimizationProjectResponse) String() string {
	return dara.Prettify(s)
}

func (s GetOptimizationProjectResponse) GoString() string {
	return s.String()
}

func (s *GetOptimizationProjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetOptimizationProjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetOptimizationProjectResponse) GetBody() *GetOptimizationProjectResponseBody {
	return s.Body
}

func (s *GetOptimizationProjectResponse) SetHeaders(v map[string]*string) *GetOptimizationProjectResponse {
	s.Headers = v
	return s
}

func (s *GetOptimizationProjectResponse) SetStatusCode(v int32) *GetOptimizationProjectResponse {
	s.StatusCode = &v
	return s
}

func (s *GetOptimizationProjectResponse) SetBody(v *GetOptimizationProjectResponseBody) *GetOptimizationProjectResponse {
	s.Body = v
	return s
}

func (s *GetOptimizationProjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
