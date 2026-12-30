// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateKnowledgeFileTitleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateKnowledgeFileTitleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateKnowledgeFileTitleResponse
	GetStatusCode() *int32
	SetBody(v *UpdateKnowledgeFileTitleResponseBody) *UpdateKnowledgeFileTitleResponse
	GetBody() *UpdateKnowledgeFileTitleResponseBody
}

type UpdateKnowledgeFileTitleResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateKnowledgeFileTitleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateKnowledgeFileTitleResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeFileTitleResponse) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeFileTitleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateKnowledgeFileTitleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateKnowledgeFileTitleResponse) GetBody() *UpdateKnowledgeFileTitleResponseBody {
	return s.Body
}

func (s *UpdateKnowledgeFileTitleResponse) SetHeaders(v map[string]*string) *UpdateKnowledgeFileTitleResponse {
	s.Headers = v
	return s
}

func (s *UpdateKnowledgeFileTitleResponse) SetStatusCode(v int32) *UpdateKnowledgeFileTitleResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateKnowledgeFileTitleResponse) SetBody(v *UpdateKnowledgeFileTitleResponseBody) *UpdateKnowledgeFileTitleResponse {
	s.Body = v
	return s
}

func (s *UpdateKnowledgeFileTitleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
