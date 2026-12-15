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
	// The physical location information of the result table in the target Paimon database of the creator. This information is returned only when the status is PUBLISHED and the caller is the creator of the Clean Room.
	Delivery *CleanRoomOutputDelivery `json:"delivery,omitempty" xml:"delivery,omitempty"`
	// The publish time of the output table as a UNIX timestamp in milliseconds. This field is empty if the table is not published.
	//
	// example:
	//
	// 1735689715000
	PublishedAt *int64 `json:"publishedAt,omitempty" xml:"publishedAt,omitempty"`
	// The total number of rows in the output results that are written and passed validation.
	//
	// example:
	//
	// 128
	RecordCount *int64 `json:"recordCount,omitempty" xml:"recordCount,omitempty"`
	// The publish status of the output table. Valid values: PUBLISHED (passed validation and published) and REJECTED (rejected due to validation failures such as row count).
	//
	// example:
	//
	// PUBLISHED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The logical output table name declared in the analysis definition.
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
