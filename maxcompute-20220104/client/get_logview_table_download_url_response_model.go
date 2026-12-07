// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLogviewTableDownloadUrlResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetLogviewTableDownloadUrlResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetLogviewTableDownloadUrlResponse
	GetStatusCode() *int32
	SetBody(v *GetLogviewTableDownloadUrlResponseBody) *GetLogviewTableDownloadUrlResponse
	GetBody() *GetLogviewTableDownloadUrlResponseBody
}

type GetLogviewTableDownloadUrlResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetLogviewTableDownloadUrlResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetLogviewTableDownloadUrlResponse) String() string {
	return dara.Prettify(s)
}

func (s GetLogviewTableDownloadUrlResponse) GoString() string {
	return s.String()
}

func (s *GetLogviewTableDownloadUrlResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetLogviewTableDownloadUrlResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetLogviewTableDownloadUrlResponse) GetBody() *GetLogviewTableDownloadUrlResponseBody {
	return s.Body
}

func (s *GetLogviewTableDownloadUrlResponse) SetHeaders(v map[string]*string) *GetLogviewTableDownloadUrlResponse {
	s.Headers = v
	return s
}

func (s *GetLogviewTableDownloadUrlResponse) SetStatusCode(v int32) *GetLogviewTableDownloadUrlResponse {
	s.StatusCode = &v
	return s
}

func (s *GetLogviewTableDownloadUrlResponse) SetBody(v *GetLogviewTableDownloadUrlResponseBody) *GetLogviewTableDownloadUrlResponse {
	s.Body = v
	return s
}

func (s *GetLogviewTableDownloadUrlResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
