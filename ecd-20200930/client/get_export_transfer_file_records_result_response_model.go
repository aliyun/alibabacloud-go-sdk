// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetExportTransferFileRecordsResultResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetExportTransferFileRecordsResultResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetExportTransferFileRecordsResultResponse
	GetStatusCode() *int32
	SetBody(v *GetExportTransferFileRecordsResultResponseBody) *GetExportTransferFileRecordsResultResponse
	GetBody() *GetExportTransferFileRecordsResultResponseBody
}

type GetExportTransferFileRecordsResultResponse struct {
	Headers    map[string]*string                              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetExportTransferFileRecordsResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetExportTransferFileRecordsResultResponse) String() string {
	return dara.Prettify(s)
}

func (s GetExportTransferFileRecordsResultResponse) GoString() string {
	return s.String()
}

func (s *GetExportTransferFileRecordsResultResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetExportTransferFileRecordsResultResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetExportTransferFileRecordsResultResponse) GetBody() *GetExportTransferFileRecordsResultResponseBody {
	return s.Body
}

func (s *GetExportTransferFileRecordsResultResponse) SetHeaders(v map[string]*string) *GetExportTransferFileRecordsResultResponse {
	s.Headers = v
	return s
}

func (s *GetExportTransferFileRecordsResultResponse) SetStatusCode(v int32) *GetExportTransferFileRecordsResultResponse {
	s.StatusCode = &v
	return s
}

func (s *GetExportTransferFileRecordsResultResponse) SetBody(v *GetExportTransferFileRecordsResultResponseBody) *GetExportTransferFileRecordsResultResponse {
	s.Body = v
	return s
}

func (s *GetExportTransferFileRecordsResultResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
