// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetExportTransferFileRecordsResultRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTaskId(v string) *GetExportTransferFileRecordsResultRequest
	GetTaskId() *string
}

type GetExportTransferFileRecordsResultRequest struct {
	// The ID of the file transfer record export task to query.
	//
	// example:
	//
	// 63f19b4c-27d0-4e85-b6a2-9cd817e4****
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s GetExportTransferFileRecordsResultRequest) String() string {
	return dara.Prettify(s)
}

func (s GetExportTransferFileRecordsResultRequest) GoString() string {
	return s.String()
}

func (s *GetExportTransferFileRecordsResultRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *GetExportTransferFileRecordsResultRequest) SetTaskId(v string) *GetExportTransferFileRecordsResultRequest {
	s.TaskId = &v
	return s
}

func (s *GetExportTransferFileRecordsResultRequest) Validate() error {
	return dara.Validate(s)
}
