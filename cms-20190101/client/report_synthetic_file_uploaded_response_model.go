// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReportSyntheticFileUploadedResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ReportSyntheticFileUploadedResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ReportSyntheticFileUploadedResponse
	GetStatusCode() *int32
	SetBody(v *ReportSyntheticFileUploadedResponseBody) *ReportSyntheticFileUploadedResponse
	GetBody() *ReportSyntheticFileUploadedResponseBody
}

type ReportSyntheticFileUploadedResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ReportSyntheticFileUploadedResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ReportSyntheticFileUploadedResponse) String() string {
	return dara.Prettify(s)
}

func (s ReportSyntheticFileUploadedResponse) GoString() string {
	return s.String()
}

func (s *ReportSyntheticFileUploadedResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ReportSyntheticFileUploadedResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ReportSyntheticFileUploadedResponse) GetBody() *ReportSyntheticFileUploadedResponseBody {
	return s.Body
}

func (s *ReportSyntheticFileUploadedResponse) SetHeaders(v map[string]*string) *ReportSyntheticFileUploadedResponse {
	s.Headers = v
	return s
}

func (s *ReportSyntheticFileUploadedResponse) SetStatusCode(v int32) *ReportSyntheticFileUploadedResponse {
	s.StatusCode = &v
	return s
}

func (s *ReportSyntheticFileUploadedResponse) SetBody(v *ReportSyntheticFileUploadedResponseBody) *ReportSyntheticFileUploadedResponse {
	s.Body = v
	return s
}

func (s *ReportSyntheticFileUploadedResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
