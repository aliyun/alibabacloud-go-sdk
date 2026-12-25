// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAsyncExportInventoryKnowledgeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AsyncExportInventoryKnowledgeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AsyncExportInventoryKnowledgeResponse
	GetStatusCode() *int32
	SetBody(v *AsyncExportInventoryKnowledgeResponseBody) *AsyncExportInventoryKnowledgeResponse
	GetBody() *AsyncExportInventoryKnowledgeResponseBody
}

type AsyncExportInventoryKnowledgeResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AsyncExportInventoryKnowledgeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AsyncExportInventoryKnowledgeResponse) String() string {
	return dara.Prettify(s)
}

func (s AsyncExportInventoryKnowledgeResponse) GoString() string {
	return s.String()
}

func (s *AsyncExportInventoryKnowledgeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AsyncExportInventoryKnowledgeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AsyncExportInventoryKnowledgeResponse) GetBody() *AsyncExportInventoryKnowledgeResponseBody {
	return s.Body
}

func (s *AsyncExportInventoryKnowledgeResponse) SetHeaders(v map[string]*string) *AsyncExportInventoryKnowledgeResponse {
	s.Headers = v
	return s
}

func (s *AsyncExportInventoryKnowledgeResponse) SetStatusCode(v int32) *AsyncExportInventoryKnowledgeResponse {
	s.StatusCode = &v
	return s
}

func (s *AsyncExportInventoryKnowledgeResponse) SetBody(v *AsyncExportInventoryKnowledgeResponseBody) *AsyncExportInventoryKnowledgeResponse {
	s.Body = v
	return s
}

func (s *AsyncExportInventoryKnowledgeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
