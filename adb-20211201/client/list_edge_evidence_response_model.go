// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEdgeEvidenceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListEdgeEvidenceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListEdgeEvidenceResponse
	GetStatusCode() *int32
	SetBody(v *ListEdgeEvidenceResponseBody) *ListEdgeEvidenceResponse
	GetBody() *ListEdgeEvidenceResponseBody
}

type ListEdgeEvidenceResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListEdgeEvidenceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListEdgeEvidenceResponse) String() string {
	return dara.Prettify(s)
}

func (s ListEdgeEvidenceResponse) GoString() string {
	return s.String()
}

func (s *ListEdgeEvidenceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListEdgeEvidenceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListEdgeEvidenceResponse) GetBody() *ListEdgeEvidenceResponseBody {
	return s.Body
}

func (s *ListEdgeEvidenceResponse) SetHeaders(v map[string]*string) *ListEdgeEvidenceResponse {
	s.Headers = v
	return s
}

func (s *ListEdgeEvidenceResponse) SetStatusCode(v int32) *ListEdgeEvidenceResponse {
	s.StatusCode = &v
	return s
}

func (s *ListEdgeEvidenceResponse) SetBody(v *ListEdgeEvidenceResponseBody) *ListEdgeEvidenceResponse {
	s.Body = v
	return s
}

func (s *ListEdgeEvidenceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
