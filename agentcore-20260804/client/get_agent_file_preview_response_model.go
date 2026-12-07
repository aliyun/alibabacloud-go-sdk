// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentFilePreviewResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAgentFilePreviewResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAgentFilePreviewResponse
	GetStatusCode() *int32
	SetBody(v *GetAgentFilePreviewResponseBody) *GetAgentFilePreviewResponse
	GetBody() *GetAgentFilePreviewResponseBody
}

type GetAgentFilePreviewResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAgentFilePreviewResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAgentFilePreviewResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAgentFilePreviewResponse) GoString() string {
	return s.String()
}

func (s *GetAgentFilePreviewResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAgentFilePreviewResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAgentFilePreviewResponse) GetBody() *GetAgentFilePreviewResponseBody {
	return s.Body
}

func (s *GetAgentFilePreviewResponse) SetHeaders(v map[string]*string) *GetAgentFilePreviewResponse {
	s.Headers = v
	return s
}

func (s *GetAgentFilePreviewResponse) SetStatusCode(v int32) *GetAgentFilePreviewResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAgentFilePreviewResponse) SetBody(v *GetAgentFilePreviewResponseBody) *GetAgentFilePreviewResponse {
	s.Body = v
	return s
}

func (s *GetAgentFilePreviewResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
