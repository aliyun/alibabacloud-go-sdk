// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDownloadBindDevicesTemplateResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DownloadBindDevicesTemplateResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DownloadBindDevicesTemplateResponse
	GetStatusCode() *int32
	SetBody(v *DownloadBindDevicesTemplateResponseBody) *DownloadBindDevicesTemplateResponse
	GetBody() *DownloadBindDevicesTemplateResponseBody
}

type DownloadBindDevicesTemplateResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DownloadBindDevicesTemplateResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DownloadBindDevicesTemplateResponse) String() string {
	return dara.Prettify(s)
}

func (s DownloadBindDevicesTemplateResponse) GoString() string {
	return s.String()
}

func (s *DownloadBindDevicesTemplateResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DownloadBindDevicesTemplateResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DownloadBindDevicesTemplateResponse) GetBody() *DownloadBindDevicesTemplateResponseBody {
	return s.Body
}

func (s *DownloadBindDevicesTemplateResponse) SetHeaders(v map[string]*string) *DownloadBindDevicesTemplateResponse {
	s.Headers = v
	return s
}

func (s *DownloadBindDevicesTemplateResponse) SetStatusCode(v int32) *DownloadBindDevicesTemplateResponse {
	s.StatusCode = &v
	return s
}

func (s *DownloadBindDevicesTemplateResponse) SetBody(v *DownloadBindDevicesTemplateResponseBody) *DownloadBindDevicesTemplateResponse {
	s.Body = v
	return s
}

func (s *DownloadBindDevicesTemplateResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
