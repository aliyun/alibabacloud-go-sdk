// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLoopieArtifactDownloadUrlResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetLoopieArtifactDownloadUrlResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetLoopieArtifactDownloadUrlResponse
	GetStatusCode() *int32
	SetBody(v *GetLoopieArtifactDownloadUrlResponseBody) *GetLoopieArtifactDownloadUrlResponse
	GetBody() *GetLoopieArtifactDownloadUrlResponseBody
}

type GetLoopieArtifactDownloadUrlResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetLoopieArtifactDownloadUrlResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetLoopieArtifactDownloadUrlResponse) String() string {
	return dara.Prettify(s)
}

func (s GetLoopieArtifactDownloadUrlResponse) GoString() string {
	return s.String()
}

func (s *GetLoopieArtifactDownloadUrlResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetLoopieArtifactDownloadUrlResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetLoopieArtifactDownloadUrlResponse) GetBody() *GetLoopieArtifactDownloadUrlResponseBody {
	return s.Body
}

func (s *GetLoopieArtifactDownloadUrlResponse) SetHeaders(v map[string]*string) *GetLoopieArtifactDownloadUrlResponse {
	s.Headers = v
	return s
}

func (s *GetLoopieArtifactDownloadUrlResponse) SetStatusCode(v int32) *GetLoopieArtifactDownloadUrlResponse {
	s.StatusCode = &v
	return s
}

func (s *GetLoopieArtifactDownloadUrlResponse) SetBody(v *GetLoopieArtifactDownloadUrlResponseBody) *GetLoopieArtifactDownloadUrlResponse {
	s.Body = v
	return s
}

func (s *GetLoopieArtifactDownloadUrlResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
