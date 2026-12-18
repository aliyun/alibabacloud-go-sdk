// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDashboardSourceUploadResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateDashboardSourceUploadResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateDashboardSourceUploadResponse
	GetStatusCode() *int32
	SetBody(v *CreateDashboardSourceUploadResponseBody) *CreateDashboardSourceUploadResponse
	GetBody() *CreateDashboardSourceUploadResponseBody
}

type CreateDashboardSourceUploadResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateDashboardSourceUploadResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateDashboardSourceUploadResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateDashboardSourceUploadResponse) GoString() string {
	return s.String()
}

func (s *CreateDashboardSourceUploadResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateDashboardSourceUploadResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateDashboardSourceUploadResponse) GetBody() *CreateDashboardSourceUploadResponseBody {
	return s.Body
}

func (s *CreateDashboardSourceUploadResponse) SetHeaders(v map[string]*string) *CreateDashboardSourceUploadResponse {
	s.Headers = v
	return s
}

func (s *CreateDashboardSourceUploadResponse) SetStatusCode(v int32) *CreateDashboardSourceUploadResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateDashboardSourceUploadResponse) SetBody(v *CreateDashboardSourceUploadResponseBody) *CreateDashboardSourceUploadResponse {
	s.Body = v
	return s
}

func (s *CreateDashboardSourceUploadResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
