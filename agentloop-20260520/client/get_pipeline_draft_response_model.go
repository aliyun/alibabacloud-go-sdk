// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPipelineDraftResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetPipelineDraftResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetPipelineDraftResponse
	GetStatusCode() *int32
	SetBody(v *GetPipelineDraftResponseBody) *GetPipelineDraftResponse
	GetBody() *GetPipelineDraftResponseBody
}

type GetPipelineDraftResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetPipelineDraftResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetPipelineDraftResponse) String() string {
	return dara.Prettify(s)
}

func (s GetPipelineDraftResponse) GoString() string {
	return s.String()
}

func (s *GetPipelineDraftResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetPipelineDraftResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetPipelineDraftResponse) GetBody() *GetPipelineDraftResponseBody {
	return s.Body
}

func (s *GetPipelineDraftResponse) SetHeaders(v map[string]*string) *GetPipelineDraftResponse {
	s.Headers = v
	return s
}

func (s *GetPipelineDraftResponse) SetStatusCode(v int32) *GetPipelineDraftResponse {
	s.StatusCode = &v
	return s
}

func (s *GetPipelineDraftResponse) SetBody(v *GetPipelineDraftResponseBody) *GetPipelineDraftResponse {
	s.Body = v
	return s
}

func (s *GetPipelineDraftResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
