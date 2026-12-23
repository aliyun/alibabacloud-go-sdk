// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLoopieArtifactsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListLoopieArtifactsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListLoopieArtifactsResponse
	GetStatusCode() *int32
	SetBody(v *ListLoopieArtifactsResponseBody) *ListLoopieArtifactsResponse
	GetBody() *ListLoopieArtifactsResponseBody
}

type ListLoopieArtifactsResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListLoopieArtifactsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListLoopieArtifactsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListLoopieArtifactsResponse) GoString() string {
	return s.String()
}

func (s *ListLoopieArtifactsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListLoopieArtifactsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListLoopieArtifactsResponse) GetBody() *ListLoopieArtifactsResponseBody {
	return s.Body
}

func (s *ListLoopieArtifactsResponse) SetHeaders(v map[string]*string) *ListLoopieArtifactsResponse {
	s.Headers = v
	return s
}

func (s *ListLoopieArtifactsResponse) SetStatusCode(v int32) *ListLoopieArtifactsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListLoopieArtifactsResponse) SetBody(v *ListLoopieArtifactsResponseBody) *ListLoopieArtifactsResponse {
	s.Body = v
	return s
}

func (s *ListLoopieArtifactsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
