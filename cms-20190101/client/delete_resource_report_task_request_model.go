// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteResourceReportTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegionId(v string) *DeleteResourceReportTaskRequest
	GetRegionId() *string
	SetReportTaskUuid(v string) *DeleteResourceReportTaskRequest
	GetReportTaskUuid() *string
}

type DeleteResourceReportTaskRequest struct {
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The UUID of the resource report task to delete.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7b5f2c8e-3a91-4d62-8e17-2c6a40f9d3b5
	ReportTaskUuid *string `json:"ReportTaskUuid,omitempty" xml:"ReportTaskUuid,omitempty"`
}

func (s DeleteResourceReportTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteResourceReportTaskRequest) GoString() string {
	return s.String()
}

func (s *DeleteResourceReportTaskRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DeleteResourceReportTaskRequest) GetReportTaskUuid() *string {
	return s.ReportTaskUuid
}

func (s *DeleteResourceReportTaskRequest) SetRegionId(v string) *DeleteResourceReportTaskRequest {
	s.RegionId = &v
	return s
}

func (s *DeleteResourceReportTaskRequest) SetReportTaskUuid(v string) *DeleteResourceReportTaskRequest {
	s.ReportTaskUuid = &v
	return s
}

func (s *DeleteResourceReportTaskRequest) Validate() error {
	return dara.Validate(s)
}
