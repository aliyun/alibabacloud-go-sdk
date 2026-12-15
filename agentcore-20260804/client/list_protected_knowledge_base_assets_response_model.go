// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListProtectedKnowledgeBaseAssetsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListProtectedKnowledgeBaseAssetsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListProtectedKnowledgeBaseAssetsResponse
	GetStatusCode() *int32
	SetBody(v *ListProtectedKnowledgeBaseAssetsResponseBody) *ListProtectedKnowledgeBaseAssetsResponse
	GetBody() *ListProtectedKnowledgeBaseAssetsResponseBody
}

type ListProtectedKnowledgeBaseAssetsResponse struct {
	Headers    map[string]*string                            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListProtectedKnowledgeBaseAssetsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListProtectedKnowledgeBaseAssetsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListProtectedKnowledgeBaseAssetsResponse) GoString() string {
	return s.String()
}

func (s *ListProtectedKnowledgeBaseAssetsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListProtectedKnowledgeBaseAssetsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListProtectedKnowledgeBaseAssetsResponse) GetBody() *ListProtectedKnowledgeBaseAssetsResponseBody {
	return s.Body
}

func (s *ListProtectedKnowledgeBaseAssetsResponse) SetHeaders(v map[string]*string) *ListProtectedKnowledgeBaseAssetsResponse {
	s.Headers = v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponse) SetStatusCode(v int32) *ListProtectedKnowledgeBaseAssetsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponse) SetBody(v *ListProtectedKnowledgeBaseAssetsResponseBody) *ListProtectedKnowledgeBaseAssetsResponse {
	s.Body = v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
