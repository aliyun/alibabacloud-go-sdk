// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetExportTransferFileRecordsResultResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetIsCompleted(v bool) *GetExportTransferFileRecordsResultResponseBody
	GetIsCompleted() *bool
	SetRequestId(v string) *GetExportTransferFileRecordsResultResponseBody
	GetRequestId() *string
	SetUrl(v string) *GetExportTransferFileRecordsResultResponseBody
	GetUrl() *string
}

type GetExportTransferFileRecordsResultResponseBody struct {
	// Indicates whether the export task is complete.
	IsCompleted *bool `json:"IsCompleted,omitempty" xml:"IsCompleted,omitempty"`
	// The unique identifier of the API request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The URL of the exported result file.
	//
	// example:
	//
	// https://example-bucket.oss-cn-shanghai.aliyuncs.com/export_folder//export-transferfile-auditlogs.csv
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
}

func (s GetExportTransferFileRecordsResultResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetExportTransferFileRecordsResultResponseBody) GoString() string {
	return s.String()
}

func (s *GetExportTransferFileRecordsResultResponseBody) GetIsCompleted() *bool {
	return s.IsCompleted
}

func (s *GetExportTransferFileRecordsResultResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetExportTransferFileRecordsResultResponseBody) GetUrl() *string {
	return s.Url
}

func (s *GetExportTransferFileRecordsResultResponseBody) SetIsCompleted(v bool) *GetExportTransferFileRecordsResultResponseBody {
	s.IsCompleted = &v
	return s
}

func (s *GetExportTransferFileRecordsResultResponseBody) SetRequestId(v string) *GetExportTransferFileRecordsResultResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetExportTransferFileRecordsResultResponseBody) SetUrl(v string) *GetExportTransferFileRecordsResultResponseBody {
	s.Url = &v
	return s
}

func (s *GetExportTransferFileRecordsResultResponseBody) Validate() error {
	return dara.Validate(s)
}
