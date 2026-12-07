// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFinishAttachmentsUploadTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *FinishAttachmentsUploadTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *FinishAttachmentsUploadTaskResponse
	GetStatusCode() *int32
	SetBody(v *FinishAttachmentsUploadTaskResponseBody) *FinishAttachmentsUploadTaskResponse
	GetBody() *FinishAttachmentsUploadTaskResponseBody
}

type FinishAttachmentsUploadTaskResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *FinishAttachmentsUploadTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s FinishAttachmentsUploadTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s FinishAttachmentsUploadTaskResponse) GoString() string {
	return s.String()
}

func (s *FinishAttachmentsUploadTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *FinishAttachmentsUploadTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *FinishAttachmentsUploadTaskResponse) GetBody() *FinishAttachmentsUploadTaskResponseBody {
	return s.Body
}

func (s *FinishAttachmentsUploadTaskResponse) SetHeaders(v map[string]*string) *FinishAttachmentsUploadTaskResponse {
	s.Headers = v
	return s
}

func (s *FinishAttachmentsUploadTaskResponse) SetStatusCode(v int32) *FinishAttachmentsUploadTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *FinishAttachmentsUploadTaskResponse) SetBody(v *FinishAttachmentsUploadTaskResponseBody) *FinishAttachmentsUploadTaskResponse {
	s.Body = v
	return s
}

func (s *FinishAttachmentsUploadTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
