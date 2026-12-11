// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeletePipelineDraftResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeletePipelineDraftResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeletePipelineDraftResponse
	GetStatusCode() *int32
	SetBody(v *DeletePipelineDraftResponseBody) *DeletePipelineDraftResponse
	GetBody() *DeletePipelineDraftResponseBody
}

type DeletePipelineDraftResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeletePipelineDraftResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeletePipelineDraftResponse) String() string {
	return dara.Prettify(s)
}

func (s DeletePipelineDraftResponse) GoString() string {
	return s.String()
}

func (s *DeletePipelineDraftResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeletePipelineDraftResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeletePipelineDraftResponse) GetBody() *DeletePipelineDraftResponseBody {
	return s.Body
}

func (s *DeletePipelineDraftResponse) SetHeaders(v map[string]*string) *DeletePipelineDraftResponse {
	s.Headers = v
	return s
}

func (s *DeletePipelineDraftResponse) SetStatusCode(v int32) *DeletePipelineDraftResponse {
	s.StatusCode = &v
	return s
}

func (s *DeletePipelineDraftResponse) SetBody(v *DeletePipelineDraftResponseBody) *DeletePipelineDraftResponse {
	s.Body = v
	return s
}

func (s *DeletePipelineDraftResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
