// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCleanRoomRunOutput interface {
	dara.Model
	String() string
	GoString() string
	SetDelivery(v *CleanRoomOutputDelivery) *CleanRoomRunOutput
	GetDelivery() *CleanRoomOutputDelivery
	SetPublishedAt(v int64) *CleanRoomRunOutput
	GetPublishedAt() *int64
	SetRecordCount(v int64) *CleanRoomRunOutput
	GetRecordCount() *int64
	SetStatus(v string) *CleanRoomRunOutput
	GetStatus() *string
	SetTableName(v string) *CleanRoomRunOutput
	GetTableName() *string
}

type CleanRoomRunOutput struct {
	// 结果表在创建者目标 Paimon 库中的物理定位信息，仅在 status 为 PUBLISHED 且调用方为 Clean Room 创建者时返回。
	Delivery *CleanRoomOutputDelivery `json:"delivery,omitempty" xml:"delivery,omitempty"`
	// 输出表发布时间，Unix 毫秒时间戳，未发布时为空。
	//
	// example:
	//
	// 1735689715000
	PublishedAt *int64 `json:"publishedAt,omitempty" xml:"publishedAt,omitempty"`
	// 实际写入并校验通过的输出结果总行数。
	//
	// example:
	//
	// 128
	RecordCount *int64 `json:"recordCount,omitempty" xml:"recordCount,omitempty"`
	// 输出表发布状态，取值：PUBLISHED（校验通过并已发布）、REJECTED（未通过行数等校验被拒绝）。
	//
	// example:
	//
	// PUBLISHED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 分析定义中声明的逻辑输出表名。
	//
	// example:
	//
	// overlap_summary
	TableName *string `json:"tableName,omitempty" xml:"tableName,omitempty"`
}

func (s CleanRoomRunOutput) String() string {
	return dara.Prettify(s)
}

func (s CleanRoomRunOutput) GoString() string {
	return s.String()
}

func (s *CleanRoomRunOutput) GetDelivery() *CleanRoomOutputDelivery {
	return s.Delivery
}

func (s *CleanRoomRunOutput) GetPublishedAt() *int64 {
	return s.PublishedAt
}

func (s *CleanRoomRunOutput) GetRecordCount() *int64 {
	return s.RecordCount
}

func (s *CleanRoomRunOutput) GetStatus() *string {
	return s.Status
}

func (s *CleanRoomRunOutput) GetTableName() *string {
	return s.TableName
}

func (s *CleanRoomRunOutput) SetDelivery(v *CleanRoomOutputDelivery) *CleanRoomRunOutput {
	s.Delivery = v
	return s
}

func (s *CleanRoomRunOutput) SetPublishedAt(v int64) *CleanRoomRunOutput {
	s.PublishedAt = &v
	return s
}

func (s *CleanRoomRunOutput) SetRecordCount(v int64) *CleanRoomRunOutput {
	s.RecordCount = &v
	return s
}

func (s *CleanRoomRunOutput) SetStatus(v string) *CleanRoomRunOutput {
	s.Status = &v
	return s
}

func (s *CleanRoomRunOutput) SetTableName(v string) *CleanRoomRunOutput {
	s.TableName = &v
	return s
}

func (s *CleanRoomRunOutput) Validate() error {
	if s.Delivery != nil {
		if err := s.Delivery.Validate(); err != nil {
			return err
		}
	}
	return nil
}
