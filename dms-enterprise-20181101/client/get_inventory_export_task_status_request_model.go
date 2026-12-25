// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetInventoryExportTaskStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExportTaskId(v int64) *GetInventoryExportTaskStatusRequest
	GetExportTaskId() *int64
}

type GetInventoryExportTaskStatusRequest struct {
	// The ID of the asynchronous export task, which is returned by AsyncExportInventoryKnowledge or AsyncExportInventoryAsset.
	//
	// This parameter is required.
	//
	// example:
	//
	// 501
	ExportTaskId *int64 `json:"ExportTaskId,omitempty" xml:"ExportTaskId,omitempty"`
}

func (s GetInventoryExportTaskStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s GetInventoryExportTaskStatusRequest) GoString() string {
	return s.String()
}

func (s *GetInventoryExportTaskStatusRequest) GetExportTaskId() *int64 {
	return s.ExportTaskId
}

func (s *GetInventoryExportTaskStatusRequest) SetExportTaskId(v int64) *GetInventoryExportTaskStatusRequest {
	s.ExportTaskId = &v
	return s
}

func (s *GetInventoryExportTaskStatusRequest) Validate() error {
	return dara.Validate(s)
}
