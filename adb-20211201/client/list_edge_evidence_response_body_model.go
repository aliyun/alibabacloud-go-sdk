// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEdgeEvidenceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListEdgeEvidenceResponseBodyData) *ListEdgeEvidenceResponseBody
	GetData() *ListEdgeEvidenceResponseBodyData
	SetRequestId(v string) *ListEdgeEvidenceResponseBody
	GetRequestId() *string
}

type ListEdgeEvidenceResponseBody struct {
	// The lineage evidence and pagination cursor between the specified source object and target object.
	Data *ListEdgeEvidenceResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 1AD222E9-E606-4A42-BF6D-8A4442913CEF
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListEdgeEvidenceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListEdgeEvidenceResponseBody) GoString() string {
	return s.String()
}

func (s *ListEdgeEvidenceResponseBody) GetData() *ListEdgeEvidenceResponseBodyData {
	return s.Data
}

func (s *ListEdgeEvidenceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListEdgeEvidenceResponseBody) SetData(v *ListEdgeEvidenceResponseBodyData) *ListEdgeEvidenceResponseBody {
	s.Data = v
	return s
}

func (s *ListEdgeEvidenceResponseBody) SetRequestId(v string) *ListEdgeEvidenceResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListEdgeEvidenceResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListEdgeEvidenceResponseBodyData struct {
	// The list of evidence records on the current page, sorted in descending lexicographical order of ProcessId.
	Items []*ListEdgeEvidenceResponseBodyDataItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The cursor for the next page. Pass this value to AfterProcessId to continue the query. This field is empty when no more pages are available.
	//
	// example:
	//
	// 202608061200000001
	NextProcessId *string `json:"NextProcessId,omitempty" xml:"NextProcessId,omitempty"`
	// The canonical physical identifier of the source object.
	//
	// example:
	//
	// TABLE.adb.123456
	SourceObjectName *string `json:"SourceObjectName,omitempty" xml:"SourceObjectName,omitempty"`
	// The canonical physical identifier of the target object.
	//
	// example:
	//
	// TABLE.adb.654321
	TargetObjectName *string `json:"TargetObjectName,omitempty" xml:"TargetObjectName,omitempty"`
}

func (s ListEdgeEvidenceResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListEdgeEvidenceResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListEdgeEvidenceResponseBodyData) GetItems() []*ListEdgeEvidenceResponseBodyDataItems {
	return s.Items
}

func (s *ListEdgeEvidenceResponseBodyData) GetNextProcessId() *string {
	return s.NextProcessId
}

func (s *ListEdgeEvidenceResponseBodyData) GetSourceObjectName() *string {
	return s.SourceObjectName
}

func (s *ListEdgeEvidenceResponseBodyData) GetTargetObjectName() *string {
	return s.TargetObjectName
}

func (s *ListEdgeEvidenceResponseBodyData) SetItems(v []*ListEdgeEvidenceResponseBodyDataItems) *ListEdgeEvidenceResponseBodyData {
	s.Items = v
	return s
}

func (s *ListEdgeEvidenceResponseBodyData) SetNextProcessId(v string) *ListEdgeEvidenceResponseBodyData {
	s.NextProcessId = &v
	return s
}

func (s *ListEdgeEvidenceResponseBodyData) SetSourceObjectName(v string) *ListEdgeEvidenceResponseBodyData {
	s.SourceObjectName = &v
	return s
}

func (s *ListEdgeEvidenceResponseBodyData) SetTargetObjectName(v string) *ListEdgeEvidenceResponseBodyData {
	s.TargetObjectName = &v
	return s
}

func (s *ListEdgeEvidenceResponseBodyData) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListEdgeEvidenceResponseBodyDataItems struct {
	// The inference confidence of the lineage relationship. HIGH indicates high confidence, and LOW indicates low confidence.
	//
	// example:
	//
	// HIGH
	Confidence *string `json:"Confidence,omitempty" xml:"Confidence,omitempty"`
	// The level of the lineage relationship. TABLE indicates the table level, and COLUMN indicates the column level.
	//
	// example:
	//
	// TABLE
	EdgeType *string `json:"EdgeType,omitempty" xml:"EdgeType,omitempty"`
	// The time when the evidence was generated. The format is yyyy-MM-dd HH:mm:ss.SSS, accurate to milliseconds.
	//
	// example:
	//
	// 2026-08-06 12:34:56.789
	EventTime *string `json:"EventTime,omitempty" xml:"EventTime,omitempty"`
	// The process ID of the lineage evidence. You can use this ID to call GetLineageEvidence to query the original SQL statement.
	//
	// example:
	//
	// 202608061234567890
	ProcessId *string `json:"ProcessId,omitempty" xml:"ProcessId,omitempty"`
	// The type of SQL operation that generated the lineage relationship. For example, INSERT_SELECT indicates that query results are written to the target table.
	//
	// example:
	//
	// INSERT_SELECT
	SqlOperation *string `json:"SqlOperation,omitempty" xml:"SqlOperation,omitempty"`
	// The time when the record was last written. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1785990900000
	UpdateTime *int64 `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
}

func (s ListEdgeEvidenceResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s ListEdgeEvidenceResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *ListEdgeEvidenceResponseBodyDataItems) GetConfidence() *string {
	return s.Confidence
}

func (s *ListEdgeEvidenceResponseBodyDataItems) GetEdgeType() *string {
	return s.EdgeType
}

func (s *ListEdgeEvidenceResponseBodyDataItems) GetEventTime() *string {
	return s.EventTime
}

func (s *ListEdgeEvidenceResponseBodyDataItems) GetProcessId() *string {
	return s.ProcessId
}

func (s *ListEdgeEvidenceResponseBodyDataItems) GetSqlOperation() *string {
	return s.SqlOperation
}

func (s *ListEdgeEvidenceResponseBodyDataItems) GetUpdateTime() *int64 {
	return s.UpdateTime
}

func (s *ListEdgeEvidenceResponseBodyDataItems) SetConfidence(v string) *ListEdgeEvidenceResponseBodyDataItems {
	s.Confidence = &v
	return s
}

func (s *ListEdgeEvidenceResponseBodyDataItems) SetEdgeType(v string) *ListEdgeEvidenceResponseBodyDataItems {
	s.EdgeType = &v
	return s
}

func (s *ListEdgeEvidenceResponseBodyDataItems) SetEventTime(v string) *ListEdgeEvidenceResponseBodyDataItems {
	s.EventTime = &v
	return s
}

func (s *ListEdgeEvidenceResponseBodyDataItems) SetProcessId(v string) *ListEdgeEvidenceResponseBodyDataItems {
	s.ProcessId = &v
	return s
}

func (s *ListEdgeEvidenceResponseBodyDataItems) SetSqlOperation(v string) *ListEdgeEvidenceResponseBodyDataItems {
	s.SqlOperation = &v
	return s
}

func (s *ListEdgeEvidenceResponseBodyDataItems) SetUpdateTime(v int64) *ListEdgeEvidenceResponseBodyDataItems {
	s.UpdateTime = &v
	return s
}

func (s *ListEdgeEvidenceResponseBodyDataItems) Validate() error {
	return dara.Validate(s)
}
