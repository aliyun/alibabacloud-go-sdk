// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPutPipelineDraftResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *PutPipelineDraftResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *PutPipelineDraftResponse
	GetStatusCode() *int32
	SetBody(v *PutPipelineDraftResponseBody) *PutPipelineDraftResponse
	GetBody() *PutPipelineDraftResponseBody
}

type PutPipelineDraftResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *PutPipelineDraftResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s PutPipelineDraftResponse) String() string {
	return dara.Prettify(s)
}

func (s PutPipelineDraftResponse) GoString() string {
	return s.String()
}

func (s *PutPipelineDraftResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *PutPipelineDraftResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *PutPipelineDraftResponse) GetBody() *PutPipelineDraftResponseBody {
	return s.Body
}

func (s *PutPipelineDraftResponse) SetHeaders(v map[string]*string) *PutPipelineDraftResponse {
	s.Headers = v
	return s
}

func (s *PutPipelineDraftResponse) SetStatusCode(v int32) *PutPipelineDraftResponse {
	s.StatusCode = &v
	return s
}

func (s *PutPipelineDraftResponse) SetBody(v *PutPipelineDraftResponseBody) *PutPipelineDraftResponse {
	s.Body = v
	return s
}

func (s *PutPipelineDraftResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
