// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLoopieArtifactUploadTokenResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateLoopieArtifactUploadTokenResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateLoopieArtifactUploadTokenResponse
	GetStatusCode() *int32
	SetBody(v *CreateLoopieArtifactUploadTokenResponseBody) *CreateLoopieArtifactUploadTokenResponse
	GetBody() *CreateLoopieArtifactUploadTokenResponseBody
}

type CreateLoopieArtifactUploadTokenResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateLoopieArtifactUploadTokenResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateLoopieArtifactUploadTokenResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateLoopieArtifactUploadTokenResponse) GoString() string {
	return s.String()
}

func (s *CreateLoopieArtifactUploadTokenResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateLoopieArtifactUploadTokenResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateLoopieArtifactUploadTokenResponse) GetBody() *CreateLoopieArtifactUploadTokenResponseBody {
	return s.Body
}

func (s *CreateLoopieArtifactUploadTokenResponse) SetHeaders(v map[string]*string) *CreateLoopieArtifactUploadTokenResponse {
	s.Headers = v
	return s
}

func (s *CreateLoopieArtifactUploadTokenResponse) SetStatusCode(v int32) *CreateLoopieArtifactUploadTokenResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateLoopieArtifactUploadTokenResponse) SetBody(v *CreateLoopieArtifactUploadTokenResponseBody) *CreateLoopieArtifactUploadTokenResponse {
	s.Body = v
	return s
}

func (s *CreateLoopieArtifactUploadTokenResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
