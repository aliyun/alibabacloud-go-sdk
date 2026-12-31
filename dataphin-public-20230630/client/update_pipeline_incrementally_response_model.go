// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePipelineIncrementallyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdatePipelineIncrementallyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdatePipelineIncrementallyResponse
	GetStatusCode() *int32
	SetBody(v *UpdatePipelineIncrementallyResponseBody) *UpdatePipelineIncrementallyResponse
	GetBody() *UpdatePipelineIncrementallyResponseBody
}

type UpdatePipelineIncrementallyResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdatePipelineIncrementallyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdatePipelineIncrementallyResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdatePipelineIncrementallyResponse) GoString() string {
	return s.String()
}

func (s *UpdatePipelineIncrementallyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdatePipelineIncrementallyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdatePipelineIncrementallyResponse) GetBody() *UpdatePipelineIncrementallyResponseBody {
	return s.Body
}

func (s *UpdatePipelineIncrementallyResponse) SetHeaders(v map[string]*string) *UpdatePipelineIncrementallyResponse {
	s.Headers = v
	return s
}

func (s *UpdatePipelineIncrementallyResponse) SetStatusCode(v int32) *UpdatePipelineIncrementallyResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdatePipelineIncrementallyResponse) SetBody(v *UpdatePipelineIncrementallyResponseBody) *UpdatePipelineIncrementallyResponse {
	s.Body = v
	return s
}

func (s *UpdatePipelineIncrementallyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
