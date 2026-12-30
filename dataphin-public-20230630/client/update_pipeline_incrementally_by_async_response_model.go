// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePipelineIncrementallyByAsyncResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdatePipelineIncrementallyByAsyncResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdatePipelineIncrementallyByAsyncResponse
	GetStatusCode() *int32
	SetBody(v *UpdatePipelineIncrementallyByAsyncResponseBody) *UpdatePipelineIncrementallyByAsyncResponse
	GetBody() *UpdatePipelineIncrementallyByAsyncResponseBody
}

type UpdatePipelineIncrementallyByAsyncResponse struct {
	Headers    map[string]*string                              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdatePipelineIncrementallyByAsyncResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdatePipelineIncrementallyByAsyncResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdatePipelineIncrementallyByAsyncResponse) GoString() string {
	return s.String()
}

func (s *UpdatePipelineIncrementallyByAsyncResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdatePipelineIncrementallyByAsyncResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdatePipelineIncrementallyByAsyncResponse) GetBody() *UpdatePipelineIncrementallyByAsyncResponseBody {
	return s.Body
}

func (s *UpdatePipelineIncrementallyByAsyncResponse) SetHeaders(v map[string]*string) *UpdatePipelineIncrementallyByAsyncResponse {
	s.Headers = v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncResponse) SetStatusCode(v int32) *UpdatePipelineIncrementallyByAsyncResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncResponse) SetBody(v *UpdatePipelineIncrementallyByAsyncResponseBody) *UpdatePipelineIncrementallyByAsyncResponse {
	s.Body = v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
