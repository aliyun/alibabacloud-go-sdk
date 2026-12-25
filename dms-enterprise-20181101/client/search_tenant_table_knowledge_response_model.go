// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSearchTenantTableKnowledgeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SearchTenantTableKnowledgeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SearchTenantTableKnowledgeResponse
	GetStatusCode() *int32
	SetBody(v *SearchTenantTableKnowledgeResponseBody) *SearchTenantTableKnowledgeResponse
	GetBody() *SearchTenantTableKnowledgeResponseBody
}

type SearchTenantTableKnowledgeResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SearchTenantTableKnowledgeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SearchTenantTableKnowledgeResponse) String() string {
	return dara.Prettify(s)
}

func (s SearchTenantTableKnowledgeResponse) GoString() string {
	return s.String()
}

func (s *SearchTenantTableKnowledgeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SearchTenantTableKnowledgeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SearchTenantTableKnowledgeResponse) GetBody() *SearchTenantTableKnowledgeResponseBody {
	return s.Body
}

func (s *SearchTenantTableKnowledgeResponse) SetHeaders(v map[string]*string) *SearchTenantTableKnowledgeResponse {
	s.Headers = v
	return s
}

func (s *SearchTenantTableKnowledgeResponse) SetStatusCode(v int32) *SearchTenantTableKnowledgeResponse {
	s.StatusCode = &v
	return s
}

func (s *SearchTenantTableKnowledgeResponse) SetBody(v *SearchTenantTableKnowledgeResponseBody) *SearchTenantTableKnowledgeResponse {
	s.Body = v
	return s
}

func (s *SearchTenantTableKnowledgeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
