// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelAgentFileUploadResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CancelAgentFileUploadResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CancelAgentFileUploadResponse
	GetStatusCode() *int32
	SetBody(v *CancelAgentFileUploadResponseBody) *CancelAgentFileUploadResponse
	GetBody() *CancelAgentFileUploadResponseBody
}

type CancelAgentFileUploadResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CancelAgentFileUploadResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CancelAgentFileUploadResponse) String() string {
	return dara.Prettify(s)
}

func (s CancelAgentFileUploadResponse) GoString() string {
	return s.String()
}

func (s *CancelAgentFileUploadResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CancelAgentFileUploadResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CancelAgentFileUploadResponse) GetBody() *CancelAgentFileUploadResponseBody {
	return s.Body
}

func (s *CancelAgentFileUploadResponse) SetHeaders(v map[string]*string) *CancelAgentFileUploadResponse {
	s.Headers = v
	return s
}

func (s *CancelAgentFileUploadResponse) SetStatusCode(v int32) *CancelAgentFileUploadResponse {
	s.StatusCode = &v
	return s
}

func (s *CancelAgentFileUploadResponse) SetBody(v *CancelAgentFileUploadResponseBody) *CancelAgentFileUploadResponse {
	s.Body = v
	return s
}

func (s *CancelAgentFileUploadResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
