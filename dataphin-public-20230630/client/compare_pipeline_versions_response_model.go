// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iComparePipelineVersionsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ComparePipelineVersionsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ComparePipelineVersionsResponse
	GetStatusCode() *int32
	SetBody(v *ComparePipelineVersionsResponseBody) *ComparePipelineVersionsResponse
	GetBody() *ComparePipelineVersionsResponseBody
}

type ComparePipelineVersionsResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ComparePipelineVersionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ComparePipelineVersionsResponse) String() string {
	return dara.Prettify(s)
}

func (s ComparePipelineVersionsResponse) GoString() string {
	return s.String()
}

func (s *ComparePipelineVersionsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ComparePipelineVersionsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ComparePipelineVersionsResponse) GetBody() *ComparePipelineVersionsResponseBody {
	return s.Body
}

func (s *ComparePipelineVersionsResponse) SetHeaders(v map[string]*string) *ComparePipelineVersionsResponse {
	s.Headers = v
	return s
}

func (s *ComparePipelineVersionsResponse) SetStatusCode(v int32) *ComparePipelineVersionsResponse {
	s.StatusCode = &v
	return s
}

func (s *ComparePipelineVersionsResponse) SetBody(v *ComparePipelineVersionsResponseBody) *ComparePipelineVersionsResponse {
	s.Body = v
	return s
}

func (s *ComparePipelineVersionsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
