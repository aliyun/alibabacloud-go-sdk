// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUploadedArtifactsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListUploadedArtifactsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListUploadedArtifactsResponse
	GetStatusCode() *int32
	SetBody(v *ListUploadedArtifactsResponseBody) *ListUploadedArtifactsResponse
	GetBody() *ListUploadedArtifactsResponseBody
}

type ListUploadedArtifactsResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListUploadedArtifactsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListUploadedArtifactsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListUploadedArtifactsResponse) GoString() string {
	return s.String()
}

func (s *ListUploadedArtifactsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListUploadedArtifactsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListUploadedArtifactsResponse) GetBody() *ListUploadedArtifactsResponseBody {
	return s.Body
}

func (s *ListUploadedArtifactsResponse) SetHeaders(v map[string]*string) *ListUploadedArtifactsResponse {
	s.Headers = v
	return s
}

func (s *ListUploadedArtifactsResponse) SetStatusCode(v int32) *ListUploadedArtifactsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListUploadedArtifactsResponse) SetBody(v *ListUploadedArtifactsResponseBody) *ListUploadedArtifactsResponse {
	s.Body = v
	return s
}

func (s *ListUploadedArtifactsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
