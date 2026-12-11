// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPipelineDraftsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListPipelineDraftsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListPipelineDraftsResponse
	GetStatusCode() *int32
	SetBody(v *ListPipelineDraftsResponseBody) *ListPipelineDraftsResponse
	GetBody() *ListPipelineDraftsResponseBody
}

type ListPipelineDraftsResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListPipelineDraftsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListPipelineDraftsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListPipelineDraftsResponse) GoString() string {
	return s.String()
}

func (s *ListPipelineDraftsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListPipelineDraftsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListPipelineDraftsResponse) GetBody() *ListPipelineDraftsResponseBody {
	return s.Body
}

func (s *ListPipelineDraftsResponse) SetHeaders(v map[string]*string) *ListPipelineDraftsResponse {
	s.Headers = v
	return s
}

func (s *ListPipelineDraftsResponse) SetStatusCode(v int32) *ListPipelineDraftsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListPipelineDraftsResponse) SetBody(v *ListPipelineDraftsResponseBody) *ListPipelineDraftsResponse {
	s.Body = v
	return s
}

func (s *ListPipelineDraftsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
