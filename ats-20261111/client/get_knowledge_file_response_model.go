// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetKnowledgeFileResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetKnowledgeFileResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetKnowledgeFileResponse
	GetStatusCode() *int32
	SetBody(v *GetKnowledgeFileResponseBody) *GetKnowledgeFileResponse
	GetBody() *GetKnowledgeFileResponseBody
}

type GetKnowledgeFileResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetKnowledgeFileResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetKnowledgeFileResponse) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeFileResponse) GoString() string {
	return s.String()
}

func (s *GetKnowledgeFileResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetKnowledgeFileResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetKnowledgeFileResponse) GetBody() *GetKnowledgeFileResponseBody {
	return s.Body
}

func (s *GetKnowledgeFileResponse) SetHeaders(v map[string]*string) *GetKnowledgeFileResponse {
	s.Headers = v
	return s
}

func (s *GetKnowledgeFileResponse) SetStatusCode(v int32) *GetKnowledgeFileResponse {
	s.StatusCode = &v
	return s
}

func (s *GetKnowledgeFileResponse) SetBody(v *GetKnowledgeFileResponseBody) *GetKnowledgeFileResponse {
	s.Body = v
	return s
}

func (s *GetKnowledgeFileResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
