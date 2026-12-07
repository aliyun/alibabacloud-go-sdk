// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAttachmentsUploadTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateAttachmentsUploadTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateAttachmentsUploadTaskResponse
	GetStatusCode() *int32
	SetBody(v *CreateAttachmentsUploadTaskResponseBody) *CreateAttachmentsUploadTaskResponse
	GetBody() *CreateAttachmentsUploadTaskResponseBody
}

type CreateAttachmentsUploadTaskResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateAttachmentsUploadTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateAttachmentsUploadTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateAttachmentsUploadTaskResponse) GoString() string {
	return s.String()
}

func (s *CreateAttachmentsUploadTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateAttachmentsUploadTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateAttachmentsUploadTaskResponse) GetBody() *CreateAttachmentsUploadTaskResponseBody {
	return s.Body
}

func (s *CreateAttachmentsUploadTaskResponse) SetHeaders(v map[string]*string) *CreateAttachmentsUploadTaskResponse {
	s.Headers = v
	return s
}

func (s *CreateAttachmentsUploadTaskResponse) SetStatusCode(v int32) *CreateAttachmentsUploadTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateAttachmentsUploadTaskResponse) SetBody(v *CreateAttachmentsUploadTaskResponseBody) *CreateAttachmentsUploadTaskResponse {
	s.Body = v
	return s
}

func (s *CreateAttachmentsUploadTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
