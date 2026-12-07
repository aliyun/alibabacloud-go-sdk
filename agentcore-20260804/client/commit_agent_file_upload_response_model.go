// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCommitAgentFileUploadResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CommitAgentFileUploadResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CommitAgentFileUploadResponse
	GetStatusCode() *int32
	SetBody(v *CommitAgentFileUploadResponseBody) *CommitAgentFileUploadResponse
	GetBody() *CommitAgentFileUploadResponseBody
}

type CommitAgentFileUploadResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CommitAgentFileUploadResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CommitAgentFileUploadResponse) String() string {
	return dara.Prettify(s)
}

func (s CommitAgentFileUploadResponse) GoString() string {
	return s.String()
}

func (s *CommitAgentFileUploadResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CommitAgentFileUploadResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CommitAgentFileUploadResponse) GetBody() *CommitAgentFileUploadResponseBody {
	return s.Body
}

func (s *CommitAgentFileUploadResponse) SetHeaders(v map[string]*string) *CommitAgentFileUploadResponse {
	s.Headers = v
	return s
}

func (s *CommitAgentFileUploadResponse) SetStatusCode(v int32) *CommitAgentFileUploadResponse {
	s.StatusCode = &v
	return s
}

func (s *CommitAgentFileUploadResponse) SetBody(v *CommitAgentFileUploadResponseBody) *CommitAgentFileUploadResponse {
	s.Body = v
	return s
}

func (s *CommitAgentFileUploadResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
