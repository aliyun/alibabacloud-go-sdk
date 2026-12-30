// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLineageEdgesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetLineageEdgesResponseBodyData) *GetLineageEdgesResponseBody
	GetData() *GetLineageEdgesResponseBodyData
	SetRequestId(v string) *GetLineageEdgesResponseBody
	GetRequestId() *string
}

type GetLineageEdgesResponseBody struct {
	// The lineage relationships of the current object and its direct upstream and downstream objects.
	Data *GetLineageEdgesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 1AD222E9-E606-4A42-BF6D-8A4442913CEF
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetLineageEdgesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetLineageEdgesResponseBody) GoString() string {
	return s.String()
}

func (s *GetLineageEdgesResponseBody) GetData() *GetLineageEdgesResponseBodyData {
	return s.Data
}

func (s *GetLineageEdgesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetLineageEdgesResponseBody) SetData(v *GetLineageEdgesResponseBodyData) *GetLineageEdgesResponseBody {
	s.Data = v
	return s
}

func (s *GetLineageEdgesResponseBody) SetRequestId(v string) *GetLineageEdgesResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetLineageEdgesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetLineageEdgesResponseBodyData struct {
	// The list of direct downstream relationships. The source object of each relationship is the object queried in this request.
	Downstream []*GetLineageEdgesResponseBodyDataDownstream `json:"Downstream,omitempty" xml:"Downstream,omitempty" type:"Repeated"`
	// The canonical physical identifier of the lineage object queried in this request.
	//
	// example:
	//
	// TABLE.adb.123456
	ObjectName *string `json:"ObjectName,omitempty" xml:"ObjectName,omitempty"`
	// The object type. TABLE indicates a table, TABLE_COLUMN indicates a column in a table, VIEW indicates a view, and VIEW_COLUMN indicates a column in a view.
	//
	// example:
	//
	// TABLE
	ObjectType *string `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
	// The list of direct upstream relationships. The target object of each relationship is the object queried in this request.
	Upstream []*GetLineageEdgesResponseBodyDataUpstream `json:"Upstream,omitempty" xml:"Upstream,omitempty" type:"Repeated"`
}

func (s GetLineageEdgesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetLineageEdgesResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetLineageEdgesResponseBodyData) GetDownstream() []*GetLineageEdgesResponseBodyDataDownstream {
	return s.Downstream
}

func (s *GetLineageEdgesResponseBodyData) GetObjectName() *string {
	return s.ObjectName
}

func (s *GetLineageEdgesResponseBodyData) GetObjectType() *string {
	return s.ObjectType
}

func (s *GetLineageEdgesResponseBodyData) GetUpstream() []*GetLineageEdgesResponseBodyDataUpstream {
	return s.Upstream
}

func (s *GetLineageEdgesResponseBodyData) SetDownstream(v []*GetLineageEdgesResponseBodyDataDownstream) *GetLineageEdgesResponseBodyData {
	s.Downstream = v
	return s
}

func (s *GetLineageEdgesResponseBodyData) SetObjectName(v string) *GetLineageEdgesResponseBodyData {
	s.ObjectName = &v
	return s
}

func (s *GetLineageEdgesResponseBodyData) SetObjectType(v string) *GetLineageEdgesResponseBodyData {
	s.ObjectType = &v
	return s
}

func (s *GetLineageEdgesResponseBodyData) SetUpstream(v []*GetLineageEdgesResponseBodyDataUpstream) *GetLineageEdgesResponseBodyData {
	s.Upstream = v
	return s
}

func (s *GetLineageEdgesResponseBodyData) Validate() error {
	if s.Downstream != nil {
		for _, item := range s.Downstream {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Upstream != nil {
		for _, item := range s.Upstream {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetLineageEdgesResponseBodyDataDownstream struct {
	// The level of the lineage relationship. TABLE indicates the table level, and COLUMN indicates the column level.
	//
	// example:
	//
	// TABLE
	EdgeType *string `json:"EdgeType,omitempty" xml:"EdgeType,omitempty"`
	// The estimated cumulative number of historical evidence records for the relationship. Retries or replays may cause duplicate counting. The RecentSeconds parameter does not affect this value.
	//
	// example:
	//
	// 12
	EvidenceCount *int64 `json:"EvidenceCount,omitempty" xml:"EvidenceCount,omitempty"`
	// The time when the last lineage event occurred for the relationship. The time is in the yyyy-MM-dd HH:mm:ss.SSS format, accurate to milliseconds.
	//
	// example:
	//
	// 2026-08-06 12:34:56.789
	LastEventTime *string `json:"LastEventTime,omitempty" xml:"LastEventTime,omitempty"`
	// The name of the catalog to which the source object belongs.
	//
	// example:
	//
	// adb
	SourceCatalog *string `json:"SourceCatalog,omitempty" xml:"SourceCatalog,omitempty"`
	// The canonical physical identifier of the source object. This value can be used as the SourceObjectName parameter in the ListEdgeEvidence operation.
	//
	// example:
	//
	// TABLE.adb.123456
	SourceObjectName *string `json:"SourceObjectName,omitempty" xml:"SourceObjectName,omitempty"`
	// The name of the database to which the source object belongs.
	//
	// example:
	//
	// sales
	SourceSchema *string `json:"SourceSchema,omitempty" xml:"SourceSchema,omitempty"`
	// The name of the table or view corresponding to the source object.
	//
	// example:
	//
	// orders
	SourceTable *string `json:"SourceTable,omitempty" xml:"SourceTable,omitempty"`
	// The name of the catalog to which the target object belongs.
	//
	// example:
	//
	// adb
	TargetCatalog *string `json:"TargetCatalog,omitempty" xml:"TargetCatalog,omitempty"`
	// The canonical physical identifier of the target object. This value can be used as the TargetObjectName parameter in the ListEdgeEvidence operation.
	//
	// example:
	//
	// TABLE.adb.654321
	TargetObjectName *string `json:"TargetObjectName,omitempty" xml:"TargetObjectName,omitempty"`
	// The name of the database to which the target object belongs.
	//
	// example:
	//
	// sales
	TargetSchema *string `json:"TargetSchema,omitempty" xml:"TargetSchema,omitempty"`
	// The name of the table or view corresponding to the target object.
	//
	// example:
	//
	// order_summary
	TargetTable *string `json:"TargetTable,omitempty" xml:"TargetTable,omitempty"`
	// The time when the record was last written. The time is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1785990900000
	UpdateTime *int64 `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
}

func (s GetLineageEdgesResponseBodyDataDownstream) String() string {
	return dara.Prettify(s)
}

func (s GetLineageEdgesResponseBodyDataDownstream) GoString() string {
	return s.String()
}

func (s *GetLineageEdgesResponseBodyDataDownstream) GetEdgeType() *string {
	return s.EdgeType
}

func (s *GetLineageEdgesResponseBodyDataDownstream) GetEvidenceCount() *int64 {
	return s.EvidenceCount
}

func (s *GetLineageEdgesResponseBodyDataDownstream) GetLastEventTime() *string {
	return s.LastEventTime
}

func (s *GetLineageEdgesResponseBodyDataDownstream) GetSourceCatalog() *string {
	return s.SourceCatalog
}

func (s *GetLineageEdgesResponseBodyDataDownstream) GetSourceObjectName() *string {
	return s.SourceObjectName
}

func (s *GetLineageEdgesResponseBodyDataDownstream) GetSourceSchema() *string {
	return s.SourceSchema
}

func (s *GetLineageEdgesResponseBodyDataDownstream) GetSourceTable() *string {
	return s.SourceTable
}

func (s *GetLineageEdgesResponseBodyDataDownstream) GetTargetCatalog() *string {
	return s.TargetCatalog
}

func (s *GetLineageEdgesResponseBodyDataDownstream) GetTargetObjectName() *string {
	return s.TargetObjectName
}

func (s *GetLineageEdgesResponseBodyDataDownstream) GetTargetSchema() *string {
	return s.TargetSchema
}

func (s *GetLineageEdgesResponseBodyDataDownstream) GetTargetTable() *string {
	return s.TargetTable
}

func (s *GetLineageEdgesResponseBodyDataDownstream) GetUpdateTime() *int64 {
	return s.UpdateTime
}

func (s *GetLineageEdgesResponseBodyDataDownstream) SetEdgeType(v string) *GetLineageEdgesResponseBodyDataDownstream {
	s.EdgeType = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataDownstream) SetEvidenceCount(v int64) *GetLineageEdgesResponseBodyDataDownstream {
	s.EvidenceCount = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataDownstream) SetLastEventTime(v string) *GetLineageEdgesResponseBodyDataDownstream {
	s.LastEventTime = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataDownstream) SetSourceCatalog(v string) *GetLineageEdgesResponseBodyDataDownstream {
	s.SourceCatalog = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataDownstream) SetSourceObjectName(v string) *GetLineageEdgesResponseBodyDataDownstream {
	s.SourceObjectName = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataDownstream) SetSourceSchema(v string) *GetLineageEdgesResponseBodyDataDownstream {
	s.SourceSchema = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataDownstream) SetSourceTable(v string) *GetLineageEdgesResponseBodyDataDownstream {
	s.SourceTable = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataDownstream) SetTargetCatalog(v string) *GetLineageEdgesResponseBodyDataDownstream {
	s.TargetCatalog = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataDownstream) SetTargetObjectName(v string) *GetLineageEdgesResponseBodyDataDownstream {
	s.TargetObjectName = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataDownstream) SetTargetSchema(v string) *GetLineageEdgesResponseBodyDataDownstream {
	s.TargetSchema = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataDownstream) SetTargetTable(v string) *GetLineageEdgesResponseBodyDataDownstream {
	s.TargetTable = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataDownstream) SetUpdateTime(v int64) *GetLineageEdgesResponseBodyDataDownstream {
	s.UpdateTime = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataDownstream) Validate() error {
	return dara.Validate(s)
}

type GetLineageEdgesResponseBodyDataUpstream struct {
	// The level of the lineage relationship. TABLE indicates the table level, and COLUMN indicates the column level.
	//
	// example:
	//
	// TABLE
	EdgeType *string `json:"EdgeType,omitempty" xml:"EdgeType,omitempty"`
	// The estimated cumulative number of historical evidence records for the relationship. Retries or replays may cause duplicate counting. The RecentSeconds parameter does not affect this value.
	//
	// example:
	//
	// 12
	EvidenceCount *int64 `json:"EvidenceCount,omitempty" xml:"EvidenceCount,omitempty"`
	// The time when the last lineage event occurred for the relationship. The time is in the yyyy-MM-dd HH:mm:ss.SSS format, accurate to milliseconds.
	//
	// example:
	//
	// 2026-08-06 12:34:56.789
	LastEventTime *string `json:"LastEventTime,omitempty" xml:"LastEventTime,omitempty"`
	// The name of the catalog to which the source object belongs.
	//
	// example:
	//
	// adb
	SourceCatalog *string `json:"SourceCatalog,omitempty" xml:"SourceCatalog,omitempty"`
	// The canonical physical identifier of the source object. This value can be used as the SourceObjectName parameter in the ListEdgeEvidence operation.
	//
	// example:
	//
	// TABLE.adb.100001
	SourceObjectName *string `json:"SourceObjectName,omitempty" xml:"SourceObjectName,omitempty"`
	// The name of the database to which the source object belongs.
	//
	// example:
	//
	// sales
	SourceSchema *string `json:"SourceSchema,omitempty" xml:"SourceSchema,omitempty"`
	// The name of the table or view corresponding to the source object.
	//
	// example:
	//
	// order_events
	SourceTable *string `json:"SourceTable,omitempty" xml:"SourceTable,omitempty"`
	// The name of the catalog to which the target object belongs.
	//
	// example:
	//
	// adb
	TargetCatalog *string `json:"TargetCatalog,omitempty" xml:"TargetCatalog,omitempty"`
	// The canonical physical identifier of the target object. This value can be used as the TargetObjectName parameter in the ListEdgeEvidence operation.
	//
	// example:
	//
	// TABLE.adb.123456
	TargetObjectName *string `json:"TargetObjectName,omitempty" xml:"TargetObjectName,omitempty"`
	// The name of the database to which the target object belongs.
	//
	// example:
	//
	// sales
	TargetSchema *string `json:"TargetSchema,omitempty" xml:"TargetSchema,omitempty"`
	// The name of the table or view corresponding to the target object.
	//
	// example:
	//
	// orders
	TargetTable *string `json:"TargetTable,omitempty" xml:"TargetTable,omitempty"`
	// The time when the record was last written. The time is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1785990900000
	UpdateTime *int64 `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
}

func (s GetLineageEdgesResponseBodyDataUpstream) String() string {
	return dara.Prettify(s)
}

func (s GetLineageEdgesResponseBodyDataUpstream) GoString() string {
	return s.String()
}

func (s *GetLineageEdgesResponseBodyDataUpstream) GetEdgeType() *string {
	return s.EdgeType
}

func (s *GetLineageEdgesResponseBodyDataUpstream) GetEvidenceCount() *int64 {
	return s.EvidenceCount
}

func (s *GetLineageEdgesResponseBodyDataUpstream) GetLastEventTime() *string {
	return s.LastEventTime
}

func (s *GetLineageEdgesResponseBodyDataUpstream) GetSourceCatalog() *string {
	return s.SourceCatalog
}

func (s *GetLineageEdgesResponseBodyDataUpstream) GetSourceObjectName() *string {
	return s.SourceObjectName
}

func (s *GetLineageEdgesResponseBodyDataUpstream) GetSourceSchema() *string {
	return s.SourceSchema
}

func (s *GetLineageEdgesResponseBodyDataUpstream) GetSourceTable() *string {
	return s.SourceTable
}

func (s *GetLineageEdgesResponseBodyDataUpstream) GetTargetCatalog() *string {
	return s.TargetCatalog
}

func (s *GetLineageEdgesResponseBodyDataUpstream) GetTargetObjectName() *string {
	return s.TargetObjectName
}

func (s *GetLineageEdgesResponseBodyDataUpstream) GetTargetSchema() *string {
	return s.TargetSchema
}

func (s *GetLineageEdgesResponseBodyDataUpstream) GetTargetTable() *string {
	return s.TargetTable
}

func (s *GetLineageEdgesResponseBodyDataUpstream) GetUpdateTime() *int64 {
	return s.UpdateTime
}

func (s *GetLineageEdgesResponseBodyDataUpstream) SetEdgeType(v string) *GetLineageEdgesResponseBodyDataUpstream {
	s.EdgeType = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataUpstream) SetEvidenceCount(v int64) *GetLineageEdgesResponseBodyDataUpstream {
	s.EvidenceCount = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataUpstream) SetLastEventTime(v string) *GetLineageEdgesResponseBodyDataUpstream {
	s.LastEventTime = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataUpstream) SetSourceCatalog(v string) *GetLineageEdgesResponseBodyDataUpstream {
	s.SourceCatalog = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataUpstream) SetSourceObjectName(v string) *GetLineageEdgesResponseBodyDataUpstream {
	s.SourceObjectName = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataUpstream) SetSourceSchema(v string) *GetLineageEdgesResponseBodyDataUpstream {
	s.SourceSchema = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataUpstream) SetSourceTable(v string) *GetLineageEdgesResponseBodyDataUpstream {
	s.SourceTable = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataUpstream) SetTargetCatalog(v string) *GetLineageEdgesResponseBodyDataUpstream {
	s.TargetCatalog = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataUpstream) SetTargetObjectName(v string) *GetLineageEdgesResponseBodyDataUpstream {
	s.TargetObjectName = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataUpstream) SetTargetSchema(v string) *GetLineageEdgesResponseBodyDataUpstream {
	s.TargetSchema = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataUpstream) SetTargetTable(v string) *GetLineageEdgesResponseBodyDataUpstream {
	s.TargetTable = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataUpstream) SetUpdateTime(v int64) *GetLineageEdgesResponseBodyDataUpstream {
	s.UpdateTime = &v
	return s
}

func (s *GetLineageEdgesResponseBodyDataUpstream) Validate() error {
	return dara.Validate(s)
}
