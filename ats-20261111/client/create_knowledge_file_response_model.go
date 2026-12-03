// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateKnowledgeFileResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateKnowledgeFileResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateKnowledgeFileResponse
	GetStatusCode() *int32
	SetBody(v *CreateKnowledgeFileResponseBody) *CreateKnowledgeFileResponse
	GetBody() *CreateKnowledgeFileResponseBody
}

type CreateKnowledgeFileResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateKnowledgeFileResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateKnowledgeFileResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeFileResponse) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeFileResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateKnowledgeFileResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateKnowledgeFileResponse) GetBody() *CreateKnowledgeFileResponseBody {
	return s.Body
}

func (s *CreateKnowledgeFileResponse) SetHeaders(v map[string]*string) *CreateKnowledgeFileResponse {
	s.Headers = v
	return s
}

func (s *CreateKnowledgeFileResponse) SetStatusCode(v int32) *CreateKnowledgeFileResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateKnowledgeFileResponse) SetBody(v *CreateKnowledgeFileResponseBody) *CreateKnowledgeFileResponse {
	s.Body = v
	return s
}

func (s *CreateKnowledgeFileResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
