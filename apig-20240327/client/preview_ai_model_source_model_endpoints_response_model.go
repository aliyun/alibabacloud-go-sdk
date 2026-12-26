// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPreviewAiModelSourceModelEndpointsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *PreviewAiModelSourceModelEndpointsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *PreviewAiModelSourceModelEndpointsResponse
	GetStatusCode() *int32
	SetBody(v *PreviewAiModelSourceModelEndpointsResponseBody) *PreviewAiModelSourceModelEndpointsResponse
	GetBody() *PreviewAiModelSourceModelEndpointsResponseBody
}

type PreviewAiModelSourceModelEndpointsResponse struct {
	Headers    map[string]*string                              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *PreviewAiModelSourceModelEndpointsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s PreviewAiModelSourceModelEndpointsResponse) String() string {
	return dara.Prettify(s)
}

func (s PreviewAiModelSourceModelEndpointsResponse) GoString() string {
	return s.String()
}

func (s *PreviewAiModelSourceModelEndpointsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *PreviewAiModelSourceModelEndpointsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *PreviewAiModelSourceModelEndpointsResponse) GetBody() *PreviewAiModelSourceModelEndpointsResponseBody {
	return s.Body
}

func (s *PreviewAiModelSourceModelEndpointsResponse) SetHeaders(v map[string]*string) *PreviewAiModelSourceModelEndpointsResponse {
	s.Headers = v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponse) SetStatusCode(v int32) *PreviewAiModelSourceModelEndpointsResponse {
	s.StatusCode = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponse) SetBody(v *PreviewAiModelSourceModelEndpointsResponseBody) *PreviewAiModelSourceModelEndpointsResponse {
	s.Body = v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
