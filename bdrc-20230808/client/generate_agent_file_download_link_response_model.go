// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGenerateAgentFileDownloadLinkResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GenerateAgentFileDownloadLinkResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GenerateAgentFileDownloadLinkResponse
	GetStatusCode() *int32
	SetBody(v *GenerateAgentFileDownloadLinkResponseBody) *GenerateAgentFileDownloadLinkResponse
	GetBody() *GenerateAgentFileDownloadLinkResponseBody
}

type GenerateAgentFileDownloadLinkResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GenerateAgentFileDownloadLinkResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GenerateAgentFileDownloadLinkResponse) String() string {
	return dara.Prettify(s)
}

func (s GenerateAgentFileDownloadLinkResponse) GoString() string {
	return s.String()
}

func (s *GenerateAgentFileDownloadLinkResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GenerateAgentFileDownloadLinkResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GenerateAgentFileDownloadLinkResponse) GetBody() *GenerateAgentFileDownloadLinkResponseBody {
	return s.Body
}

func (s *GenerateAgentFileDownloadLinkResponse) SetHeaders(v map[string]*string) *GenerateAgentFileDownloadLinkResponse {
	s.Headers = v
	return s
}

func (s *GenerateAgentFileDownloadLinkResponse) SetStatusCode(v int32) *GenerateAgentFileDownloadLinkResponse {
	s.StatusCode = &v
	return s
}

func (s *GenerateAgentFileDownloadLinkResponse) SetBody(v *GenerateAgentFileDownloadLinkResponseBody) *GenerateAgentFileDownloadLinkResponse {
	s.Body = v
	return s
}

func (s *GenerateAgentFileDownloadLinkResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
