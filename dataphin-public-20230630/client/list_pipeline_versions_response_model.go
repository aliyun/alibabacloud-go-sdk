// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPipelineVersionsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListPipelineVersionsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListPipelineVersionsResponse
	GetStatusCode() *int32
	SetBody(v *ListPipelineVersionsResponseBody) *ListPipelineVersionsResponse
	GetBody() *ListPipelineVersionsResponseBody
}

type ListPipelineVersionsResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListPipelineVersionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListPipelineVersionsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListPipelineVersionsResponse) GoString() string {
	return s.String()
}

func (s *ListPipelineVersionsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListPipelineVersionsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListPipelineVersionsResponse) GetBody() *ListPipelineVersionsResponseBody {
	return s.Body
}

func (s *ListPipelineVersionsResponse) SetHeaders(v map[string]*string) *ListPipelineVersionsResponse {
	s.Headers = v
	return s
}

func (s *ListPipelineVersionsResponse) SetStatusCode(v int32) *ListPipelineVersionsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListPipelineVersionsResponse) SetBody(v *ListPipelineVersionsResponseBody) *ListPipelineVersionsResponse {
	s.Body = v
	return s
}

func (s *ListPipelineVersionsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
